package signing_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
	"github.com/palebluedot4/pulsar/internal/signing"
)

// lockedBuffer is a buffer that one goroutine may write while another takes
// what it holds.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// take returns what was written since the last call.
func (b *lockedBuffer) take() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	defer b.buf.Reset()
	return b.buf.String()
}

// A replica logs the key it signs with once, at the first reload after the
// key's time to sign came, whether or not that reload succeeds; it logs
// neither the key it started with nor a new key that is only published.
func TestKeyChangeLogged(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// lost reports whether the database is lost once the new key is
		// loaded, so that every later reload fails.
		lost bool
	}{
		{name: "reloads succeed"},
		{name: "reloads fail", lost: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			databaseURL := postgrestest.ResolveHost(t, postgrestest.NewDatabase(t))
			synctest.Test(t, func(t *testing.T) {
				pool, err := pgxpool.New(t.Context(), databaseURL)
				if err != nil {
					t.Fatal(err)
				}
				defer pool.Close()
				keys := load(t, pool)
				var buf lockedBuffer
				ctx, cancel := context.WithCancel(t.Context())
				stopped := make(chan struct{})
				go func() {
					defer close(stopped)
					keys.Run(ctx, slog.New(slog.NewJSONHandler(&buf, nil)))
				}()
				defer func() {
					cancel()
					<-stopped
				}()
				// logged returns the lines logged since the last call, but for
				// errors, each without its time, once Run waits for the next
				// reload.
				logged := func() []map[string]any {
					synctest.Wait()
					var lines []map[string]any
					for raw := range strings.Lines(buf.take()) {
						var line map[string]any
						if err := json.Unmarshal([]byte(raw), &line); err != nil {
							t.Fatalf("log line %q is not a JSON object: %v", raw, err)
						}
						delete(line, slog.TimeKey)
						if line[slog.LevelKey] != "ERROR" {
							lines = append(lines, line)
						}
					}
					return lines
				}

				// Half an interval off the reloads, so that the new key's time
				// to sign falls between two of them.
				time.Sleep(signing.ReloadInterval / 2)
				rotated, err := signing.New(pool, secret).Rotate(t.Context())
				if err != nil {
					t.Fatalf("Rotate() error = %v", err)
				}
				time.Sleep(signing.ReloadInterval)
				synctest.Wait()
				if tt.lost {
					if _, err := pool.Exec(t.Context(), "ALTER TABLE signing_keys RENAME TO lost"); err != nil {
						t.Fatal(err)
					}
				}

				time.Sleep(time.Until(rotated.SignsFrom))
				if got := logged(); got != nil {
					t.Errorf("logged until the new key signs: %v, want nothing", got)
				}
				time.Sleep(signing.ReloadInterval / 2)
				want := []map[string]any{{"level": "INFO", "msg": "signing key changed", "kid": rotated.KID}}
				if diff := cmp.Diff(want, logged()); diff != "" {
					t.Errorf("log at the reload after the new key signs mismatch (-want +got):\n%s", diff)
				}
				time.Sleep(3 * signing.ReloadInterval)
				if got := logged(); got != nil {
					t.Errorf("logged after the change was: %v, want nothing", got)
				}
			})
		})
	}
}
