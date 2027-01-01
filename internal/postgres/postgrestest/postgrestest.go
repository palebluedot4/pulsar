// Package postgrestest gives each test a PostgreSQL database of its own.
//
// The server is named by PULSAR_TEST_DATABASE_URL, a postgres:// URL for a
// role that may create databases. A test that asks for a database while it
// is unset fails rather than skips, so a gate run without PostgreSQL cannot
// pass by testing less.
//
// A migrated database is cloned from a template, created once per set of
// migrations and named by their content's hash. Test binaries running in
// parallel, or worktrees with different migrations, therefore never share a
// database or a stale template. Each test's database is dropped when the
// test ends; templates are kept for the next run, one for each distinct set of
// migrations, so they accumulate as migrations change. While no tests run, list
// them and drop those not wanted; the next test that needs one rebuilds it:
//
//	psql "$PULSAR_TEST_DATABASE_URL" -Atc "SELECT datname FROM pg_database WHERE datname LIKE 'pulsar\_template\_%'"
//	psql "$PULSAR_TEST_DATABASE_URL" -c 'DROP DATABASE pulsar_template_<hash> WITH (FORCE)'
//
// A test binary that is killed leaves its tests' databases behind. Each is
// named by the time it was created, and a test binary that looks for its
// template also drops those over a day old that nothing is connected to.
//
// # Making a statement fail
//
// A test of how pulsar handles a failure of PostgreSQL makes PostgreSQL
// itself fail, at the step under test, in the test's own database; it
// mocks nothing. Statements that ran before that step, and those of other
// tests, succeed.
//
//   - [FailOn] makes every INSERT, UPDATE or DELETE on one table fail, by a
//     statement-level trigger that raises an exception ([RaiseException]),
//     until it is restored. The failure is immediate. An INSERT ... ON
//     CONFLICT DO UPDATE fails under INSERT and under UPDATE.
//   - [Hold] holds a lock, taken by a LOCK TABLE, SELECT ... FOR UPDATE or
//     pg_advisory_xact_lock statement, on a connection of its own; a pool
//     opened on the URL that [WithLockTimeout] returns gives up waiting for
//     it ([LockNotAvailable]). It makes reads fail, which no trigger fires
//     on, and shows whether a statement waits for a lock at all.
//     Which statements wait is PostgreSQL's table of conflicting lock
//     modes: ACCESS EXCLUSIVE stops a plain SELECT, and a row lock FOR
//     UPDATE stops a SELECT ... FOR UPDATE or FOR NO KEY UPDATE of that row.
//
// A test of statements that run at once holds a lock they need, in a
// transaction of its own, and lets them go on once [WaitBlocked] says that
// each waits for it.
//
// PostgreSQL aborts a transaction at its first error: every later
// statement fails, and COMMIT rolls back. So code that ignores the error
// of a statement inside a transaction still fails, at the next statement
// or when it commits, which a test of that statement's failure shows.
//
// Other ways were set aside. A role without a privilege needs a role on
// the server, and binds no superuser, which the role of
// PULSAR_TEST_DATABASE_URL may be. Closing the pool, or renaming a table,
// fails every later step that uses it, of every kind, not one. A pgx
// tracer that cancels a query fails it in pgx, without PostgreSQL, so the
// transaction is not aborted as a failure of PostgreSQL's would be.
package postgrestest

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/postgres"
)

const envURL = "PULSAR_TEST_DATABASE_URL"

// templateLockID is the advisory lock, taken on the server's maintenance
// database, under which a template is built. Its value is arbitrary.
const templateLockID int64 = 0x70756c736172 // "pulsar"

// setupTimeout bounds creating a template or a database.
const setupTimeout = time.Minute

// NewDatabase creates a database with every migration applied, for the test
// alone, and returns its URL. The database is dropped when the test ends.
func NewDatabase(tb testing.TB) string {
	tb.Helper()
	server := serverURL(tb)
	tmpl, err := template(server)
	if err != nil {
		tb.Fatalf("postgrestest: template database: %v", err)
	}
	return create(tb, server, tmpl)
}

// NewEmptyDatabase creates a database with no migration applied, for tests
// of migration itself, and returns its URL. The database is dropped when the
// test ends.
func NewEmptyDatabase(tb testing.TB) string {
	tb.Helper()
	return create(tb, serverURL(tb), "template0")
}

// Open returns a pool for databaseURL, closed when the test ends. Like
// [pgxpool.New], it does not connect until the pool is first used.
func Open(tb testing.TB, databaseURL string) *pgxpool.Pool {
	tb.Helper()
	pool, err := pgxpool.New(tb.Context(), databaseURL)
	if err != nil {
		tb.Fatalf("postgrestest: open pool: %v", err)
	}
	tb.Cleanup(pool.Close)
	return pool
}

// WithParam returns databaseURL with its query parameter key set to value.
// pgxpool reads those that begin with pool_, pgx those it knows, and pgx
// sends any other to PostgreSQL as a run-time parameter when it connects.
func WithParam(tb testing.TB, databaseURL, key, value string) string {
	tb.Helper()
	u, err := url.Parse(databaseURL)
	if err != nil {
		tb.Fatalf("postgrestest: parse database URL: %v", err)
	}
	editQuery(u, func(q url.Values) { q.Set(key, value) })
	return u.String()
}

// editQuery applies edit to the query of u, a database URL, and keeps every
// other parameter as pgx reads it. A "+" is itself there, while net/url
// decodes it as a space and encodes a space as "+".
func editQuery(u *url.URL, edit func(q url.Values)) {
	literal := *u
	literal.RawQuery = strings.ReplaceAll(u.RawQuery, "+", "%2B")
	q := literal.Query()
	edit(q)
	u.RawQuery = strings.ReplaceAll(q.Encode(), "+", "%20")
}

// ResolveHost returns databaseURL with its host name replaced by the first
// of its IP addresses that accepts a TCP connection on the URL's port.
//
// A pool for the result never calls net's resolver, so it can be opened
// inside a testing/synctest bubble: the resolver keeps process-wide state
// that, created inside a bubble, belongs to it, and a parallel test that
// resolves a name afterward crashes the test binary. Call ResolveHost
// outside the bubble.
func ResolveHost(tb testing.TB, databaseURL string) string {
	tb.Helper()
	u, err := url.Parse(databaseURL)
	if err != nil {
		tb.Fatalf("postgrestest: parse database URL: %v", err)
	}
	host, port := u.Hostname(), u.Port()
	if port == "" {
		port = "5432"
	}
	if net.ParseIP(host) != nil {
		return databaseURL
	}
	ctx, cancel := context.WithTimeout(tb.Context(), setupTimeout)
	defer cancel()
	addrs, err := net.DefaultResolver.LookupHost(ctx, host)
	if err != nil {
		tb.Fatalf("postgrestest: resolve %s: %v", host, err)
	}
	var d net.Dialer
	for _, addr := range addrs {
		conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(addr, port))
		if err != nil {
			continue
		}
		_ = conn.Close() // Only the dial mattered.
		u.Host = net.JoinHostPort(addr, port)
		return u.String()
	}
	tb.Fatalf("postgrestest: no address of %s accepts connections on port %s", host, port)
	return ""
}

// UnreachableURL returns the URL of a PostgreSQL server that refuses
// connections: loopback port 1, where nothing listens. The port lies below
// every ephemeral range, so the kernel never gives it to a server that a
// parallel test starts on port 0. A port freed by closing a listener could
// be, and a port bound but not listened on is no better: macOS drops
// connections to it rather than refusing them.
func UnreachableURL(tb testing.TB) string {
	tb.Helper()
	return "postgres://pulsar@127.0.0.1:1/pulsar?sslmode=disable&connect_timeout=1"
}

// The SQLSTATEs of the failures FailOn and Hold make: the exception the
// trigger raises, and a statement that waited for a lock longer than
// lock_timeout.
const (
	RaiseException   = "P0001"
	LockNotAvailable = "55P03"
)

// failFunction is the trigger function FailOn installs: it raises an
// exception that names the statement and the table.
const failFunction = `CREATE OR REPLACE FUNCTION postgrestest_fail() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
	RAISE EXCEPTION 'postgrestest: % on % fails', TG_OP, TG_TABLE_NAME;
END
$$`

// FailOn makes every statement of kind op, "INSERT", "UPDATE" or "DELETE",
// on table in the database at databaseURL fail, whether or not it would
// change a row, from now until restore is called or the test ends. A
// trigger raises the exception before the statement changes anything.
// Other statements on table, and statements on other tables, are not
// affected.
func FailOn(tb testing.TB, databaseURL, op, table string) (restore func()) {
	tb.Helper()
	switch op {
	case "INSERT", "UPDATE", "DELETE":
	default:
		tb.Fatalf("postgrestest: FailOn(%q): op must be INSERT, UPDATE or DELETE", op)
	}
	trigger := ident("postgrestest_fail_" + strings.ToLower(op))
	run := func(statements ...string) {
		tb.Helper()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(tb.Context()), setupTimeout)
		defer cancel()
		if err := execOn(ctx, databaseURL, "the test's database", statements...); err != nil {
			tb.Fatalf("postgrestest: FailOn(%s, %s): %v", op, table, err)
		}
	}
	// A statement-level trigger, so that a statement that changes no row
	// fails too.
	run(failFunction, "CREATE TRIGGER "+trigger+" BEFORE "+op+" ON "+ident(table)+" FOR EACH STATEMENT EXECUTE FUNCTION postgrestest_fail()")
	return sync.OnceFunc(func() {
		run("DROP TRIGGER " + trigger + " ON " + ident(table))
	})
}

// lockTimeout is how long a pool opened on the URL WithLockTimeout returns
// waits for a lock: long enough for a lock that pulsar's own transactions
// hold, each until it commits within a request, and short enough to keep a
// test that waits for Hold's quick.
const lockTimeout = 200 * time.Millisecond

// WithLockTimeout returns databaseURL with lock_timeout set, so that each
// statement of a pool opened on it gives up waiting for a lock that [Hold]
// holds, and fails, rather than waiting until Hold releases it.
func WithLockTimeout(tb testing.TB, databaseURL string) string {
	tb.Helper()
	return WithParam(tb, databaseURL, "lock_timeout", fmt.Sprintf("%dms", lockTimeout.Milliseconds()))
}

// Hold runs statement, which takes a lock, in a transaction on a
// connection of its own to the database at databaseURL, and holds the lock
// until release is called or the test ends. Once release returns, the
// lock is free.
func Hold(tb testing.TB, databaseURL, statement string) (release func()) {
	tb.Helper()
	ctx := context.WithoutCancel(tb.Context())
	setup, cancel := context.WithTimeout(ctx, setupTimeout)
	defer cancel()
	conn, err := pgx.Connect(setup, databaseURL)
	if err != nil {
		tb.Fatalf("postgrestest: Hold: connect: %v", err)
	}
	tx, err := conn.Begin(setup)
	if err == nil {
		_, err = tx.Exec(setup, statement)
	}
	if err != nil {
		_ = conn.Close(ctx) // The lock was not taken; there is nothing to keep.
		tb.Fatalf("postgrestest: Hold(%q): %v", statement, err)
	}
	release = sync.OnceFunc(func() {
		// ROLLBACK returns once the server has ended the transaction, and
		// its locks with it; closing the connection alone would not wait.
		// Should it fail, closing ends the transaction all the same.
		_ = tx.Rollback(ctx)
		_ = conn.Close(ctx)
	})
	tb.Cleanup(release)
	return release
}

// blockedWait bounds how long WaitBlocked waits.
const blockedWait = 10 * time.Second

// WaitBlocked returns once n backends of the database behind pool wait for
// a lock, which the test holds, so that a test of statements that run at
// once knows that each has reached the lock before it lets them go on. It
// fails the test if fewer do within 10 seconds. It waits on the real
// clock, so it must not be called in a testing/synctest bubble, which
// cannot tell a goroutine waiting for PostgreSQL from one still running.
func WaitBlocked(tb testing.TB, pool *pgxpool.Pool, n int) {
	tb.Helper()
	ctx, cancel := context.WithTimeout(tb.Context(), blockedWait)
	defer cancel()
	for blocked := 0; ; time.Sleep(5 * time.Millisecond) {
		err := pool.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'").Scan(&blocked)
		if err != nil {
			tb.Fatalf("postgrestest: WaitBlocked(%d): %d backends wait for a lock: %v", n, blocked, err)
		}
		if blocked >= n {
			return
		}
	}
}

func serverURL(tb testing.TB) *url.URL {
	tb.Helper()
	raw := os.Getenv(envURL)
	if raw == "" {
		tb.Fatalf("postgrestest: %s is not set; point it at a PostgreSQL server, e.g. postgres://localhost:5432/postgres?sslmode=disable", envURL)
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		tb.Fatalf("postgrestest: %s must be a postgres:// URL", envURL)
	}
	return u
}

// withDatabase returns server's URL with its database replaced by name.
// pgx lets a dbname or database parameter override the path, so both are
// removed.
func withDatabase(server *url.URL, name string) string {
	u := *server
	u.Path = "/" + name
	u.RawPath = ""
	editQuery(&u, func(q url.Values) {
		q.Del("dbname")
		q.Del("database")
	})
	return u.String()
}

// withConn runs f on a new connection to the database at databaseURL,
// which name describes in an error to connect, and closes the connection
// afterward.
func withConn(ctx context.Context, databaseURL, name string, f func(*pgx.Conn) error) error {
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect to %s: %v", name, err)
	}
	defer conn.Close(ctx) //nolint:errcheck // Closing after use; a failure loses nothing, and ends the session's locks.
	return f(conn)
}

// withServer runs f on a new connection to server's maintenance database,
// and closes the connection afterward.
func withServer(ctx context.Context, server *url.URL, f func(*pgx.Conn) error) error {
	return withConn(ctx, server.String(), envURL, f)
}

// exec runs each statement in turn on a new connection to server.
func exec(ctx context.Context, server *url.URL, statements ...string) error {
	return execOn(ctx, server.String(), envURL, statements...)
}

// execOn runs each statement in turn on a new connection to the database
// at databaseURL, which name describes.
func execOn(ctx context.Context, databaseURL, name string, statements ...string) error {
	return withConn(ctx, databaseURL, name, func(conn *pgx.Conn) error {
		for _, sql := range statements {
			if _, err := conn.Exec(ctx, sql); err != nil {
				return err
			}
		}
		return nil
	})
}

// createdLayout is the form of the time in a test database's name: when it
// was created, in UTC, to the second. PostgreSQL does not record when a
// database was created.
const createdLayout = "20060102150405"

// testDatabase matches the name of a test's database: the time it was
// created and a random part. A name without the time is not matched, so
// databases named before it was added are left for the maintainer to drop.
var testDatabase = regexp.MustCompile(`^pulsar_test_([0-9]{14})_[0-9a-f]{16}$`)

// databaseName returns a new name for a test's database created at now.
func databaseName(now time.Time) string {
	return "pulsar_test_" + now.UTC().Format(createdLayout) + "_" + randomHex()
}

// createdAt returns when the test's database called name was created, and
// whether name is one databaseName makes.
func createdAt(name string) (time.Time, bool) {
	m := testDatabase.FindStringSubmatch(name)
	if m == nil {
		return time.Time{}, false
	}
	created, err := time.Parse(createdLayout, m[1])
	return created, err == nil
}

// serverNow returns the time by the server's clock, which dates and judges
// every test's database, so that hosts that share a server agree, and so
// does a test in a testing/synctest bubble, whose own clock starts in 2000.
func serverNow(ctx context.Context, conn *pgx.Conn) (time.Time, error) {
	var now time.Time
	err := conn.QueryRow(ctx, "SELECT now()").Scan(&now)
	return now, err
}

// create clones tmpl into a new database, dropped when the test ends, and
// returns its URL.
func create(tb testing.TB, server *url.URL, tmpl string) string {
	tb.Helper()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(tb.Context()), setupTimeout)
	defer cancel()

	var name string
	err := withServer(ctx, server, func(conn *pgx.Conn) error {
		now, err := serverNow(ctx, conn)
		if err != nil {
			return err
		}
		name = databaseName(now)
		_, err = conn.Exec(ctx, "CREATE DATABASE "+ident(name)+" TEMPLATE "+ident(tmpl))
		return err
	})
	if err != nil {
		tb.Fatalf("postgrestest: create database: %v", err)
	}
	tb.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(tb.Context()), setupTimeout)
		defer cancel()
		if err := exec(ctx, server, "DROP DATABASE IF EXISTS "+ident(name)+" WITH (FORCE)"); err != nil {
			tb.Errorf("postgrestest: drop %s: %v", name, err)
		}
	})
	return withDatabase(server, name)
}

// templates caches, per test binary, the template for the embedded
// migrations on each server URL.
var templates sync.Map // string → func() (string, error)

// template returns the name of a migrated template database on server,
// building it if no test binary has yet.
func template(server *url.URL) (string, error) {
	build, _ := templates.LoadOrStore(server.String(), sync.OnceValues(func() (string, error) {
		return buildTemplate(server)
	}))
	return build.(func() (string, error))()
}

// buildTemplate builds the template under an advisory lock, so that test
// binaries starting together build it once. It migrates a database under a
// temporary name and renames it only when migration has succeeded, so an
// interrupted build never leaves a template that looks complete.
//
// Last, still under the lock, it drops the databases killed runs left, so
// that test binaries starting together do not drop the same ones.
func buildTemplate(server *url.URL) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()

	sum, err := migrationsSum()
	if err != nil {
		return "", err
	}
	name := "pulsar_template_" + sum
	building := name + "_building"

	err = withServer(ctx, server, func(conn *pgx.Conn) error {
		if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", templateLockID); err != nil {
			return fmt.Errorf("lock: %v", err)
		}
		defer dropStale(ctx, conn)
		var exists bool
		if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil {
			return fmt.Errorf("look up template: %v", err)
		}
		if exists {
			return nil
		}
		for _, sql := range []string{
			"DROP DATABASE IF EXISTS " + ident(building) + " WITH (FORCE)",
			"CREATE DATABASE " + ident(building) + " TEMPLATE template0",
		} {
			if _, err := conn.Exec(ctx, sql); err != nil {
				return err
			}
		}
		if err := migrate(ctx, withDatabase(server, building)); err != nil {
			return err
		}
		_, err := conn.Exec(ctx, "ALTER DATABASE "+ident(building)+" RENAME TO "+ident(name))
		return err
	})
	if err != nil {
		return "", err
	}
	return name, nil
}

// staleAfter is how old a test's database is before another run drops it:
// far longer than any run takes.
const staleAfter = 24 * time.Hour

// dropStaleTimeout bounds dropStale, which runs under the template lock:
// every other test binary waiting for the lock must get it within
// setupTimeout. What is not dropped in time is left for the next run.
const dropStaleTimeout = 2 * time.Second

// dropStale drops the tests' databases on conn's server that were created
// more than staleAfter ago and that nothing is connected to. It only tidies
// up after runs that were killed, so it ignores every error: a database it
// cannot drop stays, and no test fails for it. It does not use FORCE, so a
// database that something connects to meanwhile stays too.
func dropStale(ctx context.Context, conn *pgx.Conn) {
	ctx, cancel := context.WithTimeout(ctx, dropStaleTimeout)
	defer cancel()
	now, err := serverNow(ctx, conn)
	if err != nil {
		return
	}
	// DROP DATABASE waits five seconds for connections to a database to
	// end before it fails, so those in use are not tried.
	rows, _ := conn.Query(ctx, `SELECT datname FROM pg_database d
		WHERE NOT EXISTS (SELECT FROM pg_stat_activity a WHERE a.datname = d.datname)
		ORDER BY datname`) // CollectRows returns Query's error.
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return
	}
	for _, name := range names {
		if created, ok := createdAt(name); ok && now.Sub(created) > staleAfter {
			_, _ = conn.Exec(ctx, "DROP DATABASE IF EXISTS "+ident(name))
		}
	}
}

func migrate(ctx context.Context, databaseURL string) error {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	// The pool must be closed, and its connections gone, before the
	// database can be renamed or cloned.
	defer pool.Close()
	_, err = postgres.Migrate(ctx, pool)
	return err
}

// migrationsSum hashes the embedded migrations' names and contents.
func migrationsSum() (string, error) {
	h := sha256.New()
	fsys := postgres.Migrations()
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00", path, len(b)) // A hash.Hash never returns a write error.
		h.Write(b)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("hash migrations: %v", err)
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

func randomHex() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b) // crypto/rand.Read never returns an error.
	return hex.EncodeToString(b)
}

func ident(name string) string {
	return pgx.Identifier{name}.Sanitize()
}
