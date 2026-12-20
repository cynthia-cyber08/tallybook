package meter

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// uniqueViolationHook is a pgx.QueryTracer that runs fire once, the first
// time a query on its pool ends in a unique violation (23505). openPeriod's
// race-loser branch only runs when its INSERT collides with an open period
// a concurrent EnsureOpenPeriod got in first, and what happens next depends
// on what that concurrent caller does between the INSERT and openPeriod's
// re-fetch. The hook is how a test steps into that gap deterministically,
// against real Postgres, instead of hoping two goroutines interleave the
// right way.
type uniqueViolationHook struct {
	once sync.Once
	fire func(ctx context.Context)
}

func (h *uniqueViolationHook) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return ctx
}

func (h *uniqueViolationHook) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	var pgErr *pgconn.PgError
	if errors.As(data.Err, &pgErr) && pgErr.Code == "23505" {
		h.once.Do(func() { h.fire(ctx) })
	}
}

// tracedPool opens a second pool onto pool's own database with tracer
// installed, so the PeriodCloser under test runs its queries through the
// tracer while the test keeps an untraced pool for seeding and for the
// "concurrent caller" side of a race.
func tracedPool(t *testing.T, pool *pgxpool.Pool, tracer pgx.QueryTracer) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(pool.Config().ConnString())
	if err != nil {
		t.Fatalf("parse test pool config: %v", err)
	}
	cfg.ConnConfig.Tracer = tracer
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	traced, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("open traced pool: %v", err)
	}
	t.Cleanup(traced.Close)
	return traced
}

// countOpenPeriods returns how many open periods scope has, so a test can
// assert that a failed or deduplicated openPeriod left no extra row behind.
func countOpenPeriods(t *testing.T, pool *pgxpool.Pool, scope Scope) int {
	t.Helper()
	var n int
	err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM periods WHERE operator = $1 AND consumer = $2 AND protocol = $3 AND status = 'open'`,
		scope.Operator, scope.Consumer, scope.Protocol,
	).Scan(&n)
	if err != nil {
		t.Fatalf("count open periods: %v", err)
	}
	return n
}

// TestOpenPeriod covers every return in openPeriod: the plain insert, the
// race-loser re-fetch on a unique violation (and both ways that re-fetch
// can fail to produce a period), and an insert error that is not a unique
// violation and so must never be mistaken for a lost race.
func TestOpenPeriod(t *testing.T) {
	const (
		seededVersion = 7
		seededStart   = 900
		newVersion    = 8
		newStart      = 1000
	)

	tests := []struct {
		name  string
		scope Scope
		// seed inserts an open period in scope before openPeriod runs — the
		// period a concurrent EnsureOpenPeriod already opened.
		seed bool
		// cancelFirst cancels openPeriod's context before it is called.
		cancelFirst bool
		// onConflict runs inside the INSERT's unique violation, before
		// openPeriod re-fetches: the concurrent caller acting in the gap.
		onConflict func(t *testing.T, cancel context.CancelFunc, plain *pgxpool.Pool, seededID int64)

		wantSeeded    bool   // the returned period is the seeded one, not a new row
		wantErrPrefix string // empty: no error expected
		wantPgCode    string // SQLSTATE the error must wrap, if any
		wantCanceled  bool   // the error must match context.Canceled
		wantOpen      int    // open periods in scope afterwards
	}{
		{
			name:     "no open period in scope inserts a new one",
			scope:    testScope(),
			wantOpen: 1,
		},
		{
			// The doc comment's own case: the loser of the race adopts the
			// winner's period instead of erroring, so a request arriving at
			// the same moment as another one is still metered.
			name:       "unique violation adopts the period a concurrent call opened",
			scope:      testScope(),
			seed:       true,
			wantSeeded: true,
			wantOpen:   1,
		},
		{
			name:  "unique violation whose re-fetch fails returns the re-fetch error",
			scope: testScope(),
			seed:  true,
			onConflict: func(_ *testing.T, cancel context.CancelFunc, _ *pgxpool.Pool, _ int64) {
				cancel()
			},
			wantErrPrefix: "meter: find open period:",
			wantCanceled:  true,
			wantOpen:      1,
		},
		{
			// The winner's period was closed (a version change, or
			// CloseDuePeriods) between the INSERT and the re-fetch, so
			// there is nothing to adopt. openPeriod must report the
			// original unique violation rather than return a nil period.
			name:  "unique violation with the conflicting period closed before re-fetch returns the insert error",
			scope: testScope(),
			seed:  true,
			onConflict: func(t *testing.T, _ context.CancelFunc, plain *pgxpool.Pool, seededID int64) {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				if err := NewPeriodCloser(plain).ClosePeriod(ctx, seededID, seededStart); err != nil {
					t.Errorf("close seeded period inside the race: %v", err)
				}
			},
			wantErrPrefix: "meter: open period:",
			wantPgCode:    "23505",
			wantOpen:      0,
		},
		{
			name:          "check violation on protocol is returned, not treated as a lost race",
			scope:         Scope{Operator: testOperator, Consumer: testConsumer, Protocol: "bogus"},
			wantErrPrefix: "meter: open period:",
			wantPgCode:    "23514",
			wantOpen:      0,
		},
		{
			name:          "check violation on mpp_session without a channel is returned",
			scope:         Scope{Operator: testOperator, Consumer: testConsumer, Protocol: "mpp_session"},
			wantErrPrefix: "meter: open period:",
			wantPgCode:    "23514",
			wantOpen:      0,
		},
		{
			name:          "canceled context returns the insert error",
			scope:         testScope(),
			cancelFirst:   true,
			wantErrPrefix: "meter: open period:",
			wantCanceled:  true,
			wantOpen:      0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plain := testMeterPool(t)

			var seededID int64
			if tt.seed {
				seededID = insertOpenPeriodWithCreatedAt(t, plain, tt.scope, seededVersion, seededStart, time.Now())
			}

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			hook := &uniqueViolationHook{fire: func(context.Context) {}}
			if tt.onConflict != nil {
				hook.fire = func(context.Context) { tt.onConflict(t, cancel, plain, seededID) }
			}
			pc := NewPeriodCloser(tracedPool(t, plain, hook))

			if tt.cancelFirst {
				cancel()
			}

			var channel *string
			if tt.scope.Channel != "" {
				channel = &tt.scope.Channel
			}
			got, err := pc.openPeriod(ctx, tt.scope, channel, newVersion, newStart)

			if tt.wantErrPrefix == "" {
				if err != nil {
					t.Fatalf("openPeriod returned unexpected error: %v", err)
				}
				if got == nil {
					t.Fatal("openPeriod returned a nil period and no error")
				}
				if got.Status != "open" || got.Scope != tt.scope {
					t.Errorf("period = %+v, want an open period in scope %+v", got, tt.scope)
				}
				if tt.wantSeeded {
					if got.ID != seededID || got.PriceVersion != seededVersion || got.PeriodStart != seededStart {
						t.Errorf("period = {ID:%d PriceVersion:%d PeriodStart:%d}, want the seeded {ID:%d PriceVersion:%d PeriodStart:%d}",
							got.ID, got.PriceVersion, got.PeriodStart, seededID, seededVersion, seededStart)
					}
				} else {
					stored := fetchPeriod(t, plain, got.ID)
					if stored.PriceVersion != newVersion || stored.PeriodStart != newStart || stored.Status != "open" {
						t.Errorf("stored period = %+v, want open at version %d from ledger %d", stored, newVersion, newStart)
					}
				}
			} else {
				if err == nil {
					t.Fatalf("openPeriod returned period %+v, want an error starting %q", got, tt.wantErrPrefix)
				}
				if got != nil {
					t.Errorf("openPeriod returned period %+v alongside error %v, want nil", got, err)
				}
				if !strings.HasPrefix(err.Error(), tt.wantErrPrefix) {
					t.Errorf("error = %q, want prefix %q", err, tt.wantErrPrefix)
				}
				if tt.wantPgCode != "" {
					var pgErr *pgconn.PgError
					if !errors.As(err, &pgErr) || pgErr.Code != tt.wantPgCode {
						t.Errorf("error = %v, want it to wrap a *pgconn.PgError with code %s", err, tt.wantPgCode)
					}
				}
				if tt.wantCanceled && !errors.Is(err, context.Canceled) {
					t.Errorf("error = %v, want errors.Is(err, context.Canceled)", err)
				}
			}

			if n := countOpenPeriods(t, plain, tt.scope); n != tt.wantOpen {
				t.Errorf("open periods in scope afterwards = %d, want %d", n, tt.wantOpen)
			}
		})
	}
}
