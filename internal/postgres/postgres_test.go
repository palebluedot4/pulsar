package postgres_test

import (
	"testing"

	"github.com/palebluedot4/pulsar/internal/postgres"
)

// A pool holds at most ten connections, whatever the host's CPU count,
// unless the connection string sets pool_max_conns, in either of its forms.
// Text that only looks like the parameter does not count as setting it.
func TestOpenMaxConns(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		databaseURL string
		want        int32
	}{
		{name: "URL", databaseURL: "postgres://pulsar@127.0.0.1/pulsar", want: 10},
		{name: "keyword/value", databaseURL: "host=127.0.0.1 user=pulsar dbname=pulsar", want: 10},
		{name: "URL with pool_max_conns", databaseURL: "postgres://pulsar@127.0.0.1/pulsar?pool_max_conns=3", want: 3},
		{name: "keyword/value with pool_max_conns", databaseURL: "host=127.0.0.1 user=pulsar dbname=pulsar pool_max_conns=25", want: 25},
		{name: "another pool parameter", databaseURL: "postgres://pulsar@127.0.0.1/pulsar?pool_max_conn_lifetime=5m", want: 10},
		{name: "database named like the parameter", databaseURL: "postgres://pulsar@127.0.0.1/pool_max_conns=3", want: 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			pool, err := postgres.Open(t.Context(), tt.databaseURL)
			if err != nil {
				t.Fatalf("Open(%q) error = %v", tt.databaseURL, err)
			}
			t.Cleanup(pool.Close)
			if got := pool.Config().MaxConns; got != tt.want {
				t.Errorf("Open(%q) MaxConns = %d, want %d", tt.databaseURL, got, tt.want)
			}
		})
	}
}
