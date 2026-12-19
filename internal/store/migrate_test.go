package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// testPool connects to the local docker-compose Postgres (see
// docker-compose.yml) and returns a pool scoped to a fresh, empty database
// created for this test alone, so migration tests never interfere with each
// other or with a schema left over from a previous run.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	adminPool, err := pgxpool.New(ctx, "postgres://tallybook:tallybook@localhost:5433/tallybook?sslmode=disable")
	if err != nil {
		t.Skipf("skipping: cannot reach local postgres (is `docker compose up -d` running?): %v", err)
	}
	defer adminPool.Close()
	if err := adminPool.Ping(ctx); err != nil {
		t.Skipf("skipping: cannot reach local postgres (is `docker compose up -d` running?): %v", err)
	}

	dbName := "tb_test_" + randomSuffix()
	if _, err := adminPool.Exec(ctx, "CREATE DATABASE "+dbName); err != nil {
		t.Fatalf("create test database %s: %v", dbName, err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cleanupPool, err := pgxpool.New(cleanupCtx, "postgres://tallybook:tallybook@localhost:5433/tallybook?sslmode=disable")
		if err != nil {
			return
		}
		defer cleanupPool.Close()
		_, _ = cleanupPool.Exec(cleanupCtx, "DROP DATABASE IF EXISTS "+dbName)
	})

	pool, err := pgxpool.New(ctx, "postgres://tallybook:tallybook@localhost:5433/"+dbName+"?sslmode=disable")
	if err != nil {
		t.Fatalf("connect to test database %s: %v", dbName, err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func randomSuffix() string {
	// Good enough for test-database naming: monotonic-ish and unique per
	// process without pulling in a UUID dependency. Digits only — the name
	// is interpolated directly into CREATE/DROP DATABASE, which cannot be
	// parameterized, so it must already be a safe bare identifier.
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// FuzzParseMigrations exercises ParseMigrations with arbitrary in-memory
// filesystems and asserts two invariants that hold regardless of input:
//   - the function never panics;
//   - when it succeeds, the returned slice is in strictly ascending version order.
//
// The seed corpus covers the boundary cases the issue asks for: a valid
// sorted set, an empty filesystem (must yield ErrNoMigrations), a bad
// filename, duplicate versions, and zero-padded filenames (0010 must sort
// after 0009, never before it).
func FuzzParseMigrations(f *testing.F) {
	f.Add("0001_first.sql\x000002_second.sql\x000010_tenth.sql")
	f.Add("") // empty → ErrNoMigrations
	f.Add("not-numbered.sql")
	f.Add("0001_x.sql\x000001_y.sql") // duplicate version
	f.Add("0009_nine.sql\x000010_ten.sql")
	f.Add("0001_a.sql\x000003_c.sql") // version gap: gap is not an error

	f.Fuzz(func(t *testing.T, names string) {
		fsys := fstest.MapFS{}
		for _, name := range strings.Split(names, "\x00") {
			if name != "" {
				fsys[name] = &fstest.MapFile{Data: []byte("SELECT 1;")}
			}
		}

		migrations, err := ParseMigrations(fsys)
		if err != nil {
			if len(fsys) == 0 && !errors.Is(err, ErrNoMigrations) {
				t.Errorf("empty filesystem: got %v, want errors.Is(err, ErrNoMigrations)", err)
			}
			return
		}

		for i := 1; i < len(migrations); i++ {
			if migrations[i].Version <= migrations[i-1].Version {
				t.Fatalf(
					"migrations not in ascending version order: [%d] version=%d, [%d] version=%d",
					i-1, migrations[i-1].Version, i, migrations[i].Version,
				)
			}
		}
	})
}

func TestParseMigrations_SortsByVersion(t *testing.T) {
	fsys := fstest.MapFS{
		"0002_second.sql": {Data: []byte("SELECT 2;")},
		"0001_first.sql":  {Data: []byte("SELECT 1;")},
		"0010_tenth.sql":  {Data: []byte("SELECT 10;")},
	}

	migrations, err := ParseMigrations(fsys)
	if err != nil {
		t.Fatalf("ParseMigrations returned unexpected error: %v", err)
	}
	if len(migrations) != 3 {
		t.Fatalf("got %d migrations, want 3", len(migrations))
	}
	wantOrder := []int{1, 2, 10}
	for i, want := range wantOrder {
		if migrations[i].Version != want {
			t.Errorf("migrations[%d].Version = %d, want %d", i, migrations[i].Version, want)
		}
	}
	if migrations[0].Name != "first" {
		t.Errorf("migrations[0].Name = %q, want %q", migrations[0].Name, "first")
	}
}

func TestParseMigrations_RejectsBadFilename(t *testing.T) {
	fsys := fstest.MapFS{
		"not-numbered.sql": {Data: []byte("SELECT 1;")},
	}
	_, err := ParseMigrations(fsys)
	if err == nil {
		t.Fatal("ParseMigrations returned nil error for a malformed filename")
	}
}

func TestParseMigrations_RejectsDuplicateVersion(t *testing.T) {
	fsys := fstest.MapFS{
		"0001_first.sql":      {Data: []byte("SELECT 1;")},
		"0001_also_first.sql": {Data: []byte("SELECT 2;")},
	}
	_, err := ParseMigrations(fsys)
	if err == nil {
		t.Fatal("ParseMigrations returned nil error for a duplicate version number")
	}
}

func TestParseMigrations_EmptyDirReturnsErrNoMigrations(t *testing.T) {
	_, err := ParseMigrations(fstest.MapFS{})
	if !errors.Is(err, ErrNoMigrations) {
		t.Fatalf("ParseMigrations error = %v, want ErrNoMigrations", err)
	}
}

func TestMigrate_AppliesInOrderAndIsIdempotent(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	migrations := []Migration{
		{Version: 1, Name: "create_widgets", Filename: "0001_create_widgets.sql",
			SQL: `CREATE TABLE widgets (id BIGSERIAL PRIMARY KEY, name TEXT NOT NULL)`},
		{Version: 2, Name: "add_widget_color", Filename: "0002_add_widget_color.sql",
			SQL: `ALTER TABLE widgets ADD COLUMN color TEXT NOT NULL DEFAULT 'red'`},
	}

	applied, err := Migrate(ctx, pool, migrations)
	if err != nil {
		t.Fatalf("Migrate returned unexpected error: %v", err)
	}
	if len(applied) != 2 {
		t.Fatalf("Migrate applied %d migrations, want 2", len(applied))
	}

	// The schema change actually happened.
	var color string
	if err := pool.QueryRow(ctx,
		`INSERT INTO widgets (name) VALUES ('gear') RETURNING color`,
	).Scan(&color); err != nil {
		t.Fatalf("insert into widgets: %v", err)
	}
	if color != "red" {
		t.Errorf("color = %q, want %q", color, "red")
	}

	// Running again applies nothing and does not error, even though the
	// migrations would fail if re-executed (CREATE TABLE would collide).
	applied, err = Migrate(ctx, pool, migrations)
	if err != nil {
		t.Fatalf("Migrate returned unexpected error on second run: %v", err)
	}
	if len(applied) != 0 {
		t.Errorf("Migrate re-applied %d migrations, want 0", len(applied))
	}
}

func TestMigrate_StopsAtFirstFailureAndLeavesPriorMigrationsApplied(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	migrations := []Migration{
		{Version: 1, Name: "create_gadgets", Filename: "0001_create_gadgets.sql",
			SQL: `CREATE TABLE gadgets (id BIGSERIAL PRIMARY KEY)`},
		{Version: 2, Name: "broken", Filename: "0002_broken.sql",
			SQL: `THIS IS NOT VALID SQL`},
		{Version: 3, Name: "create_gizmos", Filename: "0003_create_gizmos.sql",
			SQL: `CREATE TABLE gizmos (id BIGSERIAL PRIMARY KEY)`},
	}

	applied, err := Migrate(ctx, pool, migrations)
	if err == nil {
		t.Fatal("Migrate returned nil error for a batch containing invalid SQL")
	}
	if len(applied) != 1 || applied[0].Version != 1 {
		t.Fatalf("Migrate applied %v before failing, want only version 1", applied)
	}

	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'gadgets')`,
	).Scan(&exists); err != nil {
		t.Fatalf("check gadgets table: %v", err)
	}
	if !exists {
		t.Error("gadgets table does not exist, but its migration should have committed before the failure")
	}

	if err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'gizmos')`,
	).Scan(&exists); err != nil {
		t.Fatalf("check gizmos table: %v", err)
	}
	if exists {
		t.Error("gizmos table exists, but its migration comes after the failed one and should not have run")
	}

	// Fixing the broken migration and re-running picks up where it left off.
	migrations[1].SQL = `CREATE TABLE fixed (id BIGSERIAL PRIMARY KEY)`
	applied, err = Migrate(ctx, pool, migrations)
	if err != nil {
		t.Fatalf("Migrate returned unexpected error after fixing the migration: %v", err)
	}
	if len(applied) != 2 {
		t.Fatalf("Migrate applied %d migrations on retry, want 2 (versions 2 and 3)", len(applied))
	}
}

func TestMigrate_NoMigrationsIsANoop(t *testing.T) {
	pool := testPool(t)
	applied, err := Migrate(context.Background(), pool, nil)
	if err != nil {
		t.Fatalf("Migrate returned unexpected error for an empty migration set: %v", err)
	}
	if len(applied) != 0 {
		t.Errorf("Migrate applied %d migrations from an empty set, want 0", len(applied))
	}
}

// ExampleMigration constructs a Migration the way a caller would, setting every
// field explicitly. The package does not fill in any fields from a zero value —
// all four fields (Version, Name, Filename, SQL) must be provided by the caller.
func ExampleMigration() {
	m := Migration{
		Version:  1,
		Name:     "create_widgets",
		Filename: "0001_create_widgets.sql",
		SQL:      `CREATE TABLE widgets (id BIGSERIAL PRIMARY KEY, name TEXT NOT NULL)`,
	}
	_ = m

	// No // Output: is asserted because Migration is a plain data structure
	// and its fields are entirely caller-specified; there is no deterministic
	// output to assert.
}

func TestMigrate_ConcurrentStartups(t *testing.T) {
	pool := testPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	migrations := []Migration{{Version: 1, Name: "concurrent", Filename: "0001_concurrent.sql",
		SQL: `SELECT pg_sleep(0.1); CREATE TABLE concurrent_widgets (id INTEGER PRIMARY KEY)`}}
	type outcome struct {
		applied []Migration
		err     error
	}
	results := make(chan outcome, 4)
	start := make(chan struct{})
	for range 4 {
		go func() {
			<-start
			applied, err := Migrate(ctx, pool, migrations)
			results <- outcome{applied, err}
		}()
	}
	close(start)
	total := 0
	for range 4 {
		result := <-results
		if result.err != nil {
			t.Errorf("concurrent migration: %v", result.err)
		}
		total += len(result.applied)
	}
	if total != 1 {
		t.Errorf("applied %d migrations across startups, want 1", total)
	}
}

// The error branches of Migrate (#473). The happy paths and the
// apply-migration failure are covered above; these drive the branches no
// test reached — the ones that decide whether a half-applied schema can
// escape, which is exactly where a silent bug would be most expensive.

// TestMigrate_AcquireFailsOnAClosedPool covers the first error return: no
// connection, no migration, and nothing reported as applied.
func TestMigrate_AcquireFailsOnAClosedPool(t *testing.T) {
	pool := testPool(t)
	pool.Close()

	applied, err := Migrate(context.Background(), pool, []Migration{
		{Version: 1, Name: "noop", Filename: "0001_noop.sql", SQL: `SELECT 1`},
	})
	if err == nil {
		t.Fatal("Migrate on a closed pool = nil error, want one")
	}
	if !strings.Contains(err.Error(), "acquire migration connection") {
		t.Errorf("error = %q, want it to name the acquire step", err)
	}
	if applied != nil {
		t.Errorf("applied = %v, want nil when no connection could be acquired", applied)
	}
}

// TestMigrate_TrackingTableCreationFails covers the branch where the
// bookkeeping table cannot be created.
//
// A read-only database is the realistic cause — a replica, or one put into
// read-only for maintenance — and the point of the branch is that Migrate
// reports it rather than carrying on. Carrying on would mean running
// migrations with no way to record them, which re-applies every one of them on
// the next startup.
//
// A pre-existing *view* called schema_migrations is not a way to reach this:
// CREATE TABLE IF NOT EXISTS skips on a name clash of any relation kind,
// rather than failing. That was the first thing this test tried.
func TestMigrate_TrackingTableCreationFails(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	database := pool.Config().ConnConfig.Database
	if _, err := pool.Exec(ctx,
		`ALTER DATABASE "`+database+`" SET default_transaction_read_only = on`,
	); err != nil {
		t.Fatalf("set the database read-only: %v", err)
	}
	// The setting applies to new sessions, so retire the pooled ones.
	pool.Reset()

	applied, err := Migrate(ctx, pool, []Migration{
		{Version: 1, Name: "noop", Filename: "0001_noop.sql", SQL: `SELECT 1`},
	})
	if err == nil {
		t.Fatal("Migrate against a read-only database = nil error, want one")
	}
	if !strings.Contains(err.Error(), "create schema_migrations tracking table") {
		t.Errorf("error = %q, want it to name the tracking table", err)
	}
	if applied != nil {
		t.Errorf("applied = %v, want nil", applied)
	}
}

// TestMigrate_ReadingAppliedVersionsFails covers the branch where the tracking
// table exists but cannot be read. A table of that name without a version
// column is the shape a hand-rolled predecessor leaves behind, and running
// migrations blind against it would be worse than refusing.
func TestMigrate_ReadingAppliedVersionsFails(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	// CREATE TABLE IF NOT EXISTS then skips, so the SELECT is what fails.
	if _, err := pool.Exec(ctx, `CREATE TABLE schema_migrations (legacy_id INT)`); err != nil {
		t.Fatalf("create legacy tracking table: %v", err)
	}

	applied, err := Migrate(ctx, pool, []Migration{
		{Version: 1, Name: "noop", Filename: "0001_noop.sql", SQL: `SELECT 1`},
	})
	if err == nil {
		t.Fatal("Migrate over an unreadable tracking table = nil error, want one")
	}
	if !strings.Contains(err.Error(), "query applied migrations") {
		t.Errorf("error = %q, want it to name the applied-migrations query", err)
	}
	if applied != nil {
		t.Errorf("applied = %v, want nil", applied)
	}
}

// TestMigrate_RecordingAppliedMigrationFails covers the branch where the
// schema change succeeds but its bookkeeping row does not.
//
// This is the branch the function's doc comment is about: "a schema change and
// its migrations row are never applied without each other". The test asserts
// the rollback actually happened — the table the migration created must not
// exist afterwards — because a failure that left the DDL behind without the
// row would re-run it on the next startup and fail there instead.
func TestMigrate_RecordingAppliedMigrationFails(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	// A tracking table that refuses the row this migration will try to write.
	if _, err := pool.Exec(ctx, `
		CREATE TABLE schema_migrations (
			version    INT PRIMARY KEY,
			name       TEXT NOT NULL,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			CONSTRAINT only_negative_versions CHECK (version < 0)
		)`); err != nil {
		t.Fatalf("create constrained tracking table: %v", err)
	}

	applied, err := Migrate(ctx, pool, []Migration{
		{Version: 1, Name: "create_sprockets", Filename: "0001_create_sprockets.sql",
			SQL: `CREATE TABLE sprockets (id BIGSERIAL PRIMARY KEY)`},
	})
	if err == nil {
		t.Fatal("Migrate with an unwritable tracking row = nil error, want one")
	}
	if !strings.Contains(err.Error(), "record migration 0001_create_sprockets.sql as applied") {
		t.Errorf("error = %q, want it to name the migration it could not record", err)
	}
	if len(applied) != 0 {
		t.Errorf("applied = %v, want none: the migration did not land", applied)
	}

	// The whole transaction rolled back, DDL included.
	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'sprockets')`,
	).Scan(&exists); err != nil {
		t.Fatalf("check for sprockets: %v", err)
	}
	if exists {
		t.Error("sprockets survived a failed migration: the schema change and its row came apart")
	}
}

// TestMigrate_CommitFails covers the last error return: everything inside the
// transaction succeeded and the commit itself failed.
//
// A deferred constraint is what makes this reachable at all — it is checked at
// COMMIT, not at the statement — and it is a fair model of the real cause,
// since a migration that adds a constraint to existing data fails exactly
// then.
func TestMigrate_CommitFails(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	applied, err := Migrate(ctx, pool, []Migration{
		{Version: 1, Name: "deferred_conflict", Filename: "0001_deferred_conflict.sql", SQL: `
			CREATE TABLE cogs (id INT);
			ALTER TABLE cogs ADD CONSTRAINT cogs_id_unique UNIQUE (id)
				DEFERRABLE INITIALLY DEFERRED;
			INSERT INTO cogs (id) VALUES (1), (1);
		`},
	})
	if err == nil {
		t.Fatal("Migrate with a deferred constraint violation = nil error, want one")
	}
	if !strings.Contains(err.Error(), "commit migration 0001_deferred_conflict.sql") {
		t.Errorf("error = %q, want it to name the commit step", err)
	}
	if len(applied) != 0 {
		t.Errorf("applied = %v, want none: the commit failed", applied)
	}

	// Nothing from the failed transaction is visible, and no row claims it was
	// applied — so the next startup retries it rather than skipping it.
	var recorded int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM schema_migrations`).Scan(&recorded); err != nil {
		t.Fatalf("count schema_migrations: %v", err)
	}
	if recorded != 0 {
		t.Errorf("schema_migrations has %d rows, want 0", recorded)
	}
}

// TestMigrate_LaterMigrationsDoNotRunAfterAFailedCommit asserts the ordering
// guarantee across the loop, not just within one iteration: once a migration
// fails to commit, the ones after it must not run on top of a database that
// never reached the state they assume.
func TestMigrate_LaterMigrationsDoNotRunAfterAFailedCommit(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	applied, err := Migrate(ctx, pool, []Migration{
		{Version: 1, Name: "create_bolts", Filename: "0001_create_bolts.sql",
			SQL: `CREATE TABLE bolts (id BIGSERIAL PRIMARY KEY)`},
		{Version: 2, Name: "deferred_conflict", Filename: "0002_deferred_conflict.sql", SQL: `
			CREATE TABLE nuts (id INT);
			ALTER TABLE nuts ADD CONSTRAINT nuts_id_unique UNIQUE (id)
				DEFERRABLE INITIALLY DEFERRED;
			INSERT INTO nuts (id) VALUES (2), (2);
		`},
		{Version: 3, Name: "create_washers", Filename: "0003_create_washers.sql",
			SQL: `CREATE TABLE washers (id BIGSERIAL PRIMARY KEY)`},
	})
	if err == nil {
		t.Fatal("Migrate = nil error, want the commit failure")
	}

	// The first migration landed and is reported; the third never ran.
	if len(applied) != 1 || applied[0].Version != 1 {
		t.Fatalf("applied = %v, want only version 1", applied)
	}
	for table, want := range map[string]bool{"bolts": true, "nuts": false, "washers": false} {
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = $1)`, table,
		).Scan(&exists); err != nil {
			t.Fatalf("check for %s: %v", table, err)
		}
		if exists != want {
			t.Errorf("table %s exists = %t, want %t", table, exists, want)
		}
	}
}

// TestMigrate_HonoursContextCancellation asserts that a cancelled context
// stops the batch rather than migrating anyway. Per CLAUDE.md §8 every
// function doing I/O honours cancellation; for a migration that matters
// because a cancelled startup must not leave a half-migrated database.
func TestMigrate_HonoursContextCancellation(t *testing.T) {
	pool := testPool(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	applied, err := Migrate(ctx, pool, []Migration{
		{Version: 1, Name: "create_rivets", Filename: "0001_create_rivets.sql",
			SQL: `CREATE TABLE rivets (id BIGSERIAL PRIMARY KEY)`},
	})
	if err == nil {
		t.Fatal("Migrate with a cancelled context = nil error, want one")
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %q, want it to wrap context.Canceled", err)
	}
	if len(applied) != 0 {
		t.Errorf("applied = %v, want none", applied)
	}

	// Nothing was migrated behind the cancellation.
	var exists bool
	if err := pool.QueryRow(context.Background(),
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'rivets')`,
	).Scan(&exists); err != nil {
		t.Fatalf("check for rivets: %v", err)
	}
	if exists {
		t.Error("rivets was created despite a cancelled context")
	}
}

// TestMigrate_LockAcquisitionFails covers the advisory-lock failure branch,
// including the connection hijack it does on the way out.
//
// Two services starting at once is the ordinary case, and
// TestMigrate_ConcurrentStartups covers it: one waits for the other. This is
// what happens when the wait does not end — a lock_timeout fires while another
// holder has the lock. The branch matters because a cancelled or timed-out
// lock response leaves ownership uncertain, so the connection is hijacked and
// closed rather than returned to the pool, where a later caller could inherit
// a session lock nobody is tracking.
func TestMigrate_LockAcquisitionFails(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	// Make the wait end in a timeout rather than a deadlock of the test. Set
	// before the holder connects, so only Migrate's own session is affected
	// by the pool reset that follows.
	database := pool.Config().ConnConfig.Database
	if _, err := pool.Exec(ctx, `ALTER DATABASE "`+database+`" SET lock_timeout = '200ms'`); err != nil {
		t.Fatalf("set lock_timeout: %v", err)
	}
	pool.Reset()

	// Hold the migration lock on a connection of our own so Migrate's attempt
	// has to wait. Unlock and release in one Cleanup: a deferred Release would
	// run before the Cleanup and leave it talking to a returned connection.
	holder, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire holder connection: %v", err)
	}
	if _, err := holder.Exec(ctx, `SELECT pg_advisory_unlock_all()`); err != nil {
		t.Fatalf("clear stale advisory locks: %v", err)
	}
	if _, err := holder.Exec(ctx, `SELECT pg_advisory_lock(724019832)`); err != nil {
		t.Fatalf("take the migration lock: %v", err)
	}
	t.Cleanup(func() {
		if _, err := holder.Exec(context.Background(), `SELECT pg_advisory_unlock(724019832)`); err != nil {
			t.Errorf("release the migration lock: %v", err)
		}
		holder.Release()
	})

	applied, err := Migrate(ctx, pool, []Migration{
		{Version: 1, Name: "create_flanges", Filename: "0001_create_flanges.sql",
			SQL: `CREATE TABLE flanges (id BIGSERIAL PRIMARY KEY)`},
	})
	if err == nil {
		t.Fatal("Migrate while another holder has the lock = nil error, want a timeout")
	}
	if !strings.Contains(err.Error(), "lock migrations") {
		t.Errorf("error = %q, want it to name the lock step", err)
	}
	if applied != nil {
		t.Errorf("applied = %v, want nil: the migration never started", applied)
	}

	// Nothing ran behind the failed lock.
	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'flanges')`,
	).Scan(&exists); err != nil {
		t.Fatalf("check for flanges: %v", err)
	}
	if exists {
		t.Error("flanges was created without the migration lock")
	}
}
