package stellar

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// inMemoryTransport serves a Client's requests from handler without a
// socket. pollTransaction sleeps pollInterval between polls and gives up
// after pollTimeout (30s); both are constants. Running it inside a
// synctest bubble puts those sleeps on the bubble's fake clock, so the
// timeout path takes no real time. That only works if nothing in the
// bubble waits on real network I/O, which would stop the fake clock from
// advancing, so the recorded fixtures are replayed in memory rather than
// over httptest.Server.
type inMemoryTransport struct {
	handler http.Handler
	calls   atomic.Int32
}

func (tr *inMemoryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// A real transport fails a request whose context is already done
	// before it touches the network. Do the same, so a canceled caller
	// sees the error a real client would return.
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	tr.calls.Add(1)
	rec := httptest.NewRecorder()
	tr.handler.ServeHTTP(rec, req)
	return rec.Result(), nil
}

// TestPollTransaction covers every return in pollTransaction: a settled
// result, a GetTransaction error (on the first poll or a later one), the
// pollTimeout give-up, and the caller's context ending while it waits
// between polls.
func TestPollTransaction(t *testing.T) {
	const hash = "a55f146e117abdd29fb6643168e10f03fca79a761091355ea03effff3d44739a"

	tests := []struct {
		name string
		// getTransaction lists the recorded responses replayed for
		// successive getTransaction calls; the last one repeats.
		getTransaction []string
		// callerTimeout, if set, bounds the caller's context.
		callerTimeout time.Duration
		cancelFirst   bool

		wantStatus  string        // the settled status, when no error is expected
		wantCalls   int32         // getTransaction calls made
		wantElapsed time.Duration // fake-clock time spent in pollTransaction

		wantErrContains string
		wantRPCCode     int // the *RPCError code the error must wrap
		wantErrIs       error
		wantBareCtxErr  bool // the context error is returned unwrapped
	}{
		{
			name:           "settled on the first poll returns at once",
			getTransaction: []string{"get_transaction_success"},
			wantStatus:     GetTransactionStatusSuccess,
			wantCalls:      1,
			wantElapsed:    0,
		},
		{
			name:           "not found then settled keeps polling every pollInterval",
			getTransaction: []string{"get_transaction_not_found", "get_transaction_not_found", "get_transaction_success"},
			wantStatus:     GetTransactionStatusSuccess,
			wantCalls:      3,
			wantElapsed:    2 * pollInterval,
		},
		{
			// The JSON-RPC error envelope is the same for every method;
			// this is the recorded invalid-params error the node returns.
			name:            "rpc error on the first poll is returned wrapped",
			getTransaction:  []string{"send_transaction_error"},
			wantCalls:       1,
			wantElapsed:     0,
			wantErrContains: "stellar: poll transaction " + hash + ":",
			wantRPCCode:     -32602,
		},
		{
			// A failed getTransaction is not retried, even after earlier
			// polls succeeded with NOT_FOUND: it is returned at once.
			name:            "rpc error on a later poll stops polling",
			getTransaction:  []string{"get_transaction_not_found", "send_transaction_error"},
			wantCalls:       2,
			wantElapsed:     pollInterval,
			wantErrContains: "stellar: poll transaction " + hash + ":",
			wantRPCCode:     -32602,
		},
		{
			// The deadline is checked after each NOT_FOUND, so the last
			// poll is the first one past pollTimeout: one at t=0, one per
			// pollInterval up to and including pollTimeout, and one more.
			name:            "never settling gives up after pollTimeout",
			getTransaction:  []string{"get_transaction_not_found"},
			wantCalls:       int32(pollTimeout/pollInterval) + 2,
			wantElapsed:     pollTimeout + pollInterval,
			wantErrContains: "stellar: transaction " + hash + " did not settle within " + pollTimeout.String(),
		},
		{
			// A caller deadline shorter than pollTimeout wins, and its
			// error comes back as is so the caller can match it.
			name:           "caller deadline ending between polls returns the context error",
			getTransaction: []string{"get_transaction_not_found"},
			callerTimeout:  5 * time.Second,
			wantCalls:      3, // t=0s, 2s and 4s; the deadline lands mid-wait
			wantElapsed:    5 * time.Second,
			wantErrIs:      context.DeadlineExceeded,
			wantBareCtxErr: true,
		},
		{
			name:            "caller context already canceled fails the first poll",
			getTransaction:  []string{"get_transaction_success"},
			cancelFirst:     true,
			wantCalls:       0,
			wantElapsed:     0,
			wantErrContains: "stellar: poll transaction " + hash + ":",
			wantErrIs:       context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				handler, err := sequencedFixtureHandler(map[string][]string{"getTransaction": tt.getTransaction})
				if err != nil {
					t.Fatalf("build fixture handler: %v", err)
				}
				transport := &inMemoryTransport{handler: handler}
				client := NewClient("http://soroban-rpc.invalid", &http.Client{Transport: transport})

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if tt.callerTimeout > 0 {
					ctx, cancel = context.WithTimeout(ctx, tt.callerTimeout)
					defer cancel()
				}
				if tt.cancelFirst {
					cancel()
				}

				start := time.Now()
				result, err := pollTransaction(ctx, client, hash)
				elapsed := time.Since(start)
				calls := transport.calls.Load()

				if calls != tt.wantCalls {
					t.Errorf("getTransaction calls = %d, want %d", calls, tt.wantCalls)
				}
				if elapsed != tt.wantElapsed {
					t.Errorf("elapsed = %s, want %s", elapsed, tt.wantElapsed)
				}

				if tt.wantStatus != "" {
					if err != nil {
						t.Fatalf("pollTransaction returned unexpected error: %v", err)
					}
					if result == nil || result.Status != tt.wantStatus || result.TxHash != hash {
						t.Fatalf("result = %+v, want status %s for %s", result, tt.wantStatus, hash)
					}
					return
				}

				if err == nil {
					t.Fatalf("pollTransaction returned %+v, want an error", result)
				}
				if result != nil {
					t.Errorf("pollTransaction returned %+v alongside error %v, want nil", result, err)
				}
				if tt.wantErrContains != "" && !strings.Contains(err.Error(), tt.wantErrContains) {
					t.Errorf("error = %q, want it to contain %q", err, tt.wantErrContains)
				}
				if tt.wantRPCCode != 0 {
					var rpcErr *RPCError
					if !errors.As(err, &rpcErr) || rpcErr.Code != tt.wantRPCCode {
						t.Errorf("error = %v, want it to wrap an *RPCError with code %d", err, tt.wantRPCCode)
					}
				}
				if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
					t.Errorf("error = %v, want errors.Is(err, %v)", err, tt.wantErrIs)
				}
				if tt.wantBareCtxErr && err != ctx.Err() {
					t.Errorf("error = %v, want the context's own error %v returned unwrapped", err, ctx.Err())
				}
			})
		})
	}
}
