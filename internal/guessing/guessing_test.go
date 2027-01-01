package guessing_test

import (
	"bytes"
	"context"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/guessing"
	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

// subject is the Subject of the End-User the tests count attempts at.
const subject = "7c9e6679-7425-40de-944b-e07fc1f90ae7"

// newLimiter returns a Limiter on the database at databaseURL, and the
// pool it uses. Called inside a testing/synctest bubble, so that the test
// controls the clock, it opens the pool there, as signing's tests do;
// databaseURL must name an address rather than a host name.
func newLimiter(t *testing.T, databaseURL string) (*pgxpool.Pool, *guessing.Limiter) {
	t.Helper()
	pool := postgrestest.Open(t, databaseURL)
	return pool, guessing.New(pool, []byte("secret"))
}

// attempt makes an attempt at target and returns how long until the next
// may be made, or 0 if this one was made.
func attempt(t *testing.T, l *guessing.Limiter, target guessing.Target) time.Duration {
	t.Helper()
	wait, err := l.Attempt(t.Context(), target)
	if err != nil {
		t.Fatalf("Attempt() error = %v", err)
	}
	return wait
}

// attemptN makes n attempts at target and returns an error if one of them was
// refused.
func attemptN(ctx context.Context, l *guessing.Limiter, target guessing.Target, n int) error {
	for i := range n {
		wait, err := l.Attempt(ctx, target)
		if err != nil {
			return fmt.Errorf("Attempt() number %d error = %v", i+1, err)
		}
		if wait != 0 {
			return fmt.Errorf("Attempt() number %d = %v, want 0", i+1, wait)
		}
	}
	return nil
}

// REQ-OAUTH-45: five attempts are made at once; after them each must wait
// a second, then two, doubling up to fifteen minutes. One that comes
// sooner is refused, with the time left rounded up to a second, and is
// not counted.
func TestAttemptDelay(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
	synctest.Test(t, func(t *testing.T) {
		_, l := newLimiter(t, databaseURL)
		alice := l.EndUser(subject)
		if err := attemptN(t.Context(), l, alice, 5); err != nil {
			t.Fatal(err)
		}
		const s = time.Second
		for _, want := range []time.Duration{s, 2 * s, 4 * s, 8 * s, 16 * s, 32 * s, 64 * s, 128 * s, 256 * s, 512 * s, 15 * time.Minute, 15 * time.Minute} {
			if got := attempt(t, l, alice); got != want {
				t.Fatalf("Attempt() at once = %v, want %v", got, want)
			}
			time.Sleep(want - time.Nanosecond)
			if got := attempt(t, l, alice); got != time.Second {
				t.Fatalf("Attempt() a nanosecond before its time = %v, want %v", got, time.Second)
			}
			time.Sleep(time.Nanosecond)
			if got := attempt(t, l, alice); got != 0 {
				t.Fatalf("Attempt() %v after the last = %v, want 0", want, got)
			}
		}
	})
}

// REQ-OAUTH-45: a success clears the count, so that the five attempts
// after it are made at once.
func TestAttemptSucceeded(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
	synctest.Test(t, func(t *testing.T) {
		_, l := newLimiter(t, databaseURL)
		alice := l.EndUser(subject)
		if err := attemptN(t.Context(), l, alice, 5); err != nil {
			t.Fatal(err)
		}
		if err := l.Succeeded(t.Context(), alice); err != nil {
			t.Fatalf("Succeeded() error = %v", err)
		}
		if err := attemptN(t.Context(), l, alice, 5); err != nil {
			t.Fatal(err)
		}
		if got := attempt(t, l, alice); got != time.Second {
			t.Errorf("Attempt() after five more = %v, want %v", got, time.Second)
		}
	})
}

// REQ-OAUTH-45: the count is forgotten a day after the last attempt, and
// not before.
func TestAttemptForgotten(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		sleep time.Duration
		want  time.Duration // the wait for the attempt after the one made then
	}{
		{name: "a_day_later", sleep: 24 * time.Hour, want: 0},
		{name: "a_nanosecond_before_a_day", sleep: 24*time.Hour - time.Nanosecond, want: 2 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
			synctest.Test(t, func(t *testing.T) {
				_, l := newLimiter(t, databaseURL)
				alice := l.EndUser(subject)
				if err := attemptN(t.Context(), l, alice, 5); err != nil {
					t.Fatal(err)
				}
				time.Sleep(tt.sleep)
				if err := attemptN(t.Context(), l, alice, 1); err != nil {
					t.Fatal(err)
				}
				if got := attempt(t, l, alice); got != tt.want {
					t.Errorf("Attempt() %v after five, and one then = %v, want %v", tt.sleep, got, tt.want)
				}
			})
		})
	}
}

// REQ-OAUTH-45: each Target has a count of its own: an End-User's, a
// username's, and each under the secret of its Limiter.
func TestAttemptTargets(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
	synctest.Test(t, func(t *testing.T) {
		pool, l := newLimiter(t, databaseURL)
		if err := attemptN(t.Context(), l, l.EndUser(subject), 5); err != nil {
			t.Fatal(err)
		}
		if got := attempt(t, l, l.EndUser(subject)); got != time.Second {
			t.Fatalf("Attempt() at the End-User after five = %v, want %v", got, time.Second)
		}
		other := guessing.New(pool, []byte("another secret"))
		for name, target := range map[string]guessing.Target{
			"the username alike":                l.Username(subject),
			"another End-User":                  l.EndUser("0b5c3c62-1f3e-4f2b-9f43-8c1d2e3f4a5b"),
			"the End-User under another secret": other.EndUser(subject),
			"the username under another secret": other.Username(subject),
		} {
			if got := attempt(t, l, target); got != 0 {
				t.Errorf("Attempt() at %s = %v, want 0", name, got)
			}
		}
	})
}

// REQ-OAUTH-45: attempts made at once are counted one at a time, so that
// no more get through than made one after another would.
func TestAttemptsAtOnce(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
	synctest.Test(t, func(t *testing.T) {
		_, l := newLimiter(t, databaseURL)
		alice := l.EndUser(subject)
		if err := attemptN(t.Context(), l, alice, 4); err != nil {
			t.Fatal(err)
		}
		var (
			mu    sync.Mutex
			waits = map[time.Duration]int{}
			wg    sync.WaitGroup
		)
		for range 10 {
			wg.Go(func() {
				wait, err := l.Attempt(t.Context(), alice)
				if err != nil {
					t.Errorf("Attempt() error = %v", err)
					return
				}
				mu.Lock()
				waits[wait]++
				mu.Unlock()
			})
		}
		wg.Wait()
		want := map[time.Duration]int{0: 1, time.Second: 9}
		if diff := cmp.Diff(want, waits); diff != "" {
			t.Errorf("waits of 10 attempts at once after 4 mismatch (-want +got):\n%s", diff)
		}
	})
}

// REQ-OAUTH-45: attempts made at once are each counted, though none has
// been when the last begins. TestAttemptsAtOnce checks how long such
// attempts must wait, but not that they overlap. Here a transaction locks
// the Target's row until all of them wait for it, on the real clock, so
// there are no more than the five that are free.
func TestAttemptsAtOnceAreEachCounted(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.NewDatabase(t)
	pool := postgrestest.Open(t, databaseURL)
	l := guessing.New(pool, []byte("secret"))
	alice := l.EndUser(subject)
	if err := attemptN(t.Context(), l, alice, 1); err != nil {
		t.Fatal(err)
	}

	release := postgrestest.Hold(t, databaseURL, "SELECT FROM login_attempts FOR UPDATE")
	errs := make(chan error, 4)
	for range cap(errs) {
		go func() {
			_, err := l.Attempt(t.Context(), alice)
			errs <- err
		}()
	}
	// By a pool of its own: the attempts may hold every connection of the
	// other.
	postgrestest.WaitBlocked(t, postgrestest.Open(t, databaseURL), cap(errs))
	release()
	for range cap(errs) {
		if err := <-errs; err != nil {
			t.Errorf("Attempt() at once with others error = %v", err)
		}
	}
	var attempts int
	if err := pool.QueryRow(t.Context(), "SELECT attempts FROM login_attempts").Scan(&attempts); err != nil {
		t.Fatal(err)
	}
	if want := 1 + cap(errs); attempts != want {
		t.Errorf("attempts counted after one and then %d at once = %d, want %d", cap(errs), attempts, want)
	}
}

// REQ-OAUTH-45: an attempt made while another at the same Target is being
// counted waits for it, and counts on from it, whether the other is the
// Target's first, one more, or a success that clears the count, and
// whatever isolation level the server gives a transaction by default.
func TestAttemptWaitsForAnother(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// before is run before the other attempt, which runs other. $1 in
		// either is the Target, counted once.
		before, other string
		want          int // attempts counted once both have ended
	}{
		{
			// Its next_attempt is long past, since the server's clock may be
			// ahead of this host's, by which Attempt compares it.
			name:   "the_first",
			before: "DELETE FROM login_attempts WHERE target = $1",
			other:  "INSERT INTO login_attempts (target, attempts, next_attempt, delete_after) VALUES ($1, 1, now() - interval '1 hour', now() + interval '1 day')",
			want:   2,
		},
		{name: "one_more", other: "UPDATE login_attempts SET attempts = attempts + 1 WHERE target = $1", want: 3},
		{name: "a_success", other: "DELETE FROM login_attempts WHERE target = $1", want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pool := postgrestest.Open(t, postgrestest.WithParam(t, postgrestest.NewDatabase(t), "default_transaction_isolation", "serializable"))
			l := guessing.New(pool, []byte("secret"))
			alice := l.EndUser(subject)
			if err := attemptN(t.Context(), l, alice, 1); err != nil {
				t.Fatal(err)
			}
			var target []byte
			if err := pool.QueryRow(t.Context(), "SELECT target FROM login_attempts").Scan(&target); err != nil {
				t.Fatal(err)
			}
			if tt.before != "" {
				if _, err := pool.Exec(t.Context(), tt.before, target); err != nil {
					t.Fatal(err)
				}
			}

			// The other attempt, in progress: it has counted, or cleared the count,
			// and not yet committed.
			tx, err := pool.Begin(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(context.WithoutCancel(t.Context())) //nolint:errcheck // After Commit it does nothing; before, the test has failed.
			if _, err := tx.Exec(t.Context(), tt.other, target); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				_, err := l.Attempt(t.Context(), alice)
				done <- err
			}()
			postgrestest.WaitBlocked(t, pool, 1)
			if err := tx.Commit(t.Context()); err != nil {
				t.Fatal(err)
			}
			if err := <-done; err != nil {
				t.Fatalf("Attempt() after waiting for another error = %v", err)
			}
			var got int
			if err := pool.QueryRow(t.Context(), "SELECT attempts FROM login_attempts").Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("attempts counted = %d, want %d", got, tt.want)
			}
		})
	}
}

// What a username's attempts are counted against is stored as an HMAC,
// never as typed, since a username may be a password typed into the
// wrong field.
func TestAttemptStoresNoUsername(t *testing.T) {
	t.Parallel()

	databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
	synctest.Test(t, func(t *testing.T) {
		pool, l := newLimiter(t, databaseURL)
		const typed = "correct horse battery staple"
		if err := attemptN(t.Context(), l, l.Username(typed), 1); err != nil {
			t.Fatal(err)
		}
		rows, err := pool.Query(t.Context(), "SELECT target FROM login_attempts")
		if err != nil {
			t.Fatal(err)
		}
		targets, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
		if err != nil {
			t.Fatal(err)
		}
		if len(targets) != 1 {
			t.Fatalf("login_attempts has %d rows, want 1", len(targets))
		}
		if got := targets[0]; len(got) != 32 || bytes.Contains(got, []byte(typed)) {
			t.Errorf("login_attempts.target = %q, want a 32-byte HMAC", got)
		}
	})
}
