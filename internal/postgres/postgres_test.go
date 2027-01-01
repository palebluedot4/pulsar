package postgres_test

import (
	_ "embed"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/palebluedot4/pulsar/internal/postgres"
	"github.com/palebluedot4/pulsar/internal/postgres/postgrestest"
)

//go:embed schema_check.sql
var schemaCheck string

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
		{name: "keyword_value", databaseURL: "host=127.0.0.1 user=pulsar dbname=pulsar", want: 10},
		{name: "URL_with_pool_max_conns", databaseURL: "postgres://pulsar@127.0.0.1/pulsar?pool_max_conns=3", want: 3},
		{name: "keyword_value_with_pool_max_conns", databaseURL: "host=127.0.0.1 user=pulsar dbname=pulsar pool_max_conns=25", want: 25},
		{name: "another_pool_parameter", databaseURL: "postgres://pulsar@127.0.0.1/pulsar?pool_max_conn_lifetime=5m", want: 10},
		{name: "database_named_like_the_parameter", databaseURL: "postgres://pulsar@127.0.0.1/pool_max_conns=3", want: 10},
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

// TestSchema looks at the result of all migrations, which a linter of single
// files cannot see: for a foreign key without an index, and for a column of a
// type that PostgreSQL advises against.
func TestSchema(t *testing.T) {
	t.Parallel()
	type fault struct{ Object, Fault string }
	rows, err := postgrestest.Open(t, postgrestest.NewDatabase(t)).Query(t.Context(), schemaCheck)
	if err != nil {
		t.Fatal(err)
	}
	faults, err := pgx.CollectRows(rows, pgx.RowToStructByPos[fault])
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range faults {
		t.Errorf("schema: %s: %s", f.Object, f.Fault)
	}
}
