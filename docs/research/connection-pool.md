# Connection pool settings

Surveyed 2026-12-23. It asks whether pulsar should set pgxpool's settings in
code, document the `pool_*` connection string parameters, or change nothing;
and, if code sets a default, how an operator's parameter still wins. pulsar
opens its pool with `pgxpool.New(ctx, cfg.DatabaseURL)` and so takes every
default. How the pool is closed is in
[server-lifecycle.md](server-lifecycle.md). #126 decided both, as recommended
below; the text describes pulsar before it.

Read from source: pgx v5.13.0, both the version pulsar pins and the latest
release; Go 1.27.5 (pulsar pinned 1.27.4 until #121); Keycloak 26.8.4, Ory Hydra
v26.2.0, Zitadel v4.23.2, Dex v2.46.1, Authelia v4.39.28, authentik 2026.11.1,
Coder v2.39.8, OpenFGA v1.23.1, ntfy v2.39.0, Gitea v28.5.0 and Grafana v13.4.1.
PostgreSQL's documentation was read at version 19. Anything not confirmed is
marked **UNVERIFIED**.

## What pulsar does now

- `cmd/pulsar/main.go` calls `pgxpool.New` twice: for the server and for
  `pulsar keys rotate`.
- `internal/config/config.go` parses `PULSAR_DATABASE_URL` with
  `pgxpool.ParseConfig` to validate it, and discards the result. A comment
  there says the string may carry pgxpool settings.
- `docs/configuration.md` does not mention `pool_*`, so an operator cannot
  learn of them from pulsar's documentation.

## Findings

### pgxpool's defaults

From [pool.go](https://github.com/jackc/pgx/blob/v5.13.0/pgxpool/pool.go):

| Parameter                       | Default                             | What it does                                                                                                                    |
| ------------------------------- | ----------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `pool_max_conns`                | Greater of 4 and `runtime.NumCPU()` | The pool's maximum size                                                                                                         |
| `pool_min_conns`                | 0                                   | Connections kept open                                                                                                           |
| `pool_min_idle_conns`           | 0                                   | Idle connections kept ready; the documentation prefers it to `pool_min_conns` for latency                                       |
| `pool_max_conn_lifetime`        | 1 hour                              | Age at which a connection is closed                                                                                             |
| `pool_max_conn_lifetime_jitter` | 0                                   | Random addition to the lifetime. It "helps prevent all connections from being closed at the exact same time, starving the pool" |
| `pool_max_conn_idle_time`       | 30 minutes                          | Idle time after which a connection is closed                                                                                    |
| `pool_health_check_period`      | 1 minute                            | How often the limits above are checked                                                                                          |
| `pool_ping_timeout`             | 0, no timeout                       | Limit on the ping of an idle connection when it is acquired                                                                     |

Only the first depends on the machine.

### `runtime.NumCPU` in a container

- [`NumCPU`](https://pkg.go.dev/runtime#NumCPU) is "the number of logical CPUs
  usable by the current process", read once at startup. Its documentation
  does not mention a CPU quota.
- [`GOMAXPROCS`](https://pkg.go.dev/runtime#GOMAXPROCS) does take the cgroup
  quota into account on Linux,
  [since Go 1.25](https://go.dev/doc/go1.25). pgxpool does not use it.

So a container limited to one CPU on a 32-CPU node gets a pool of 32, and the
same image gets 4 on a small node. This is inferred from the two sources; it
was not run on Linux, so it is **UNVERIFIED** in practice. In the issue that
proposed this default,
[pgx's maintainer wrote](https://github.com/jackc/pgx/issues/231) that the
maximum "should usually be determined by the server".

### PostgreSQL's guidance

- [`max_connections`](https://www.postgresql.org/docs/current/runtime-config-connection.html)
  is "typically 100", of which `superuser_reserved_connections` keeps 3.
  Raising it makes the server allocate more resources, shared memory
  included.
- The
  [PostgreSQL wiki](https://wiki.postgresql.org/wiki/Number_Of_Database_Connections)
  gives a starting point for active connections across all clients:
  "((core_count \* 2) + effective_spindle_count)", counting the database
  server's cores. The page was last edited in 2014 and says the formula is
  less certain for SSDs.

Both make the right maximum a property of the database server divided by the
number of replicas, not of the client's CPU count.

### What others set

| Project   | Maximum open                | Other defaults                           | Operator's setting                                                                                                                                   |
| --------- | --------------------------- | ---------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| Zitadel   | 10                          | 5 idle, lifetime 30 min, idle time 5 min | [Configuration file](https://github.com/zitadel/zitadel/blob/v4.23.2/cmd/defaults.yaml#L276); it uses pgxpool                                        |
| Coder     | 10                          | A third of the maximum idle              | [Flag](https://github.com/coder/coder/blob/v2.39.8/codersdk/deployment.go#L3824)                                                                     |
| ntfy      | 10                          | Idle maximum equal to the open maximum   | [`pool_max_conns`](https://github.com/binwiederhier/ntfy/blob/v2.39.0/db/pg/pg.go#L48) in the connection string                                      |
| Dex       | 5                           | 5 idle                                   | [Configuration file](https://github.com/dexidp/dex/blob/v2.46.1/storage/sql/config.go#L63)                                                           |
| OpenFGA   | 30                          | 10 idle                                  | [Configuration](https://github.com/openfga/openfga/blob/v1.23.1/pkg/server/config/config.go#L886)                                                    |
| Hydra     | Twice the usable CPUs       | Idle equal to the usable CPUs            | [`max_conns`](https://github.com/ory/hydra/blob/v26.2.0/oryx/sqlcon/message.go#L24) and others in the connection string                              |
| Keycloak  | 100                         |                                          | [`db-pool-max-size`](https://github.com/keycloak/keycloak/blob/26.8.4/quarkus/config-api/src/main/java/org/keycloak/config/DatabaseOptions.java#L95) |
| Grafana   | Unlimited                   | 2 idle, lifetime 4 h                     | [Configuration file](https://github.com/grafana/grafana/blob/v13.4.1/conf/defaults.ini#L297)                                                         |
| Gitea     | Unlimited                   | 2 idle                                   | [Configuration file](https://github.com/go-gitea/gitea/blob/v28.5.0/custom/conf/app.example.ini#L426)                                                |
| Authelia  | `database/sql`'s, unlimited |                                          | None found                                                                                                                                           |
| authentik | No pool; one per request    |                                          | [Django's settings](https://github.com/goauthentik/authentik/blob/version/2026.11.1/authentik/lib/default.yml)                                       |

Most set a fixed number. Hydra derives one from the CPU count, but uses the
smaller of `GOMAXPROCS` and `NumCPU`, which avoids the container problem.
None of the entries above that list a lifetime also sets a jitter.

### Lifetime jitter, idle and minimum connections

These matter when many connections open together and so expire together, or
when the cost of opening one shows in latency. pulsar's pool is small, and
opens connections as requests need them. pgx's defaults already close idle
and old connections. No source read gives a reason to change them for a
service of this size.

### Statement and lock timeouts

[PostgreSQL](https://www.postgresql.org/docs/current/runtime-config-client.html)
leaves `statement_timeout`, `lock_timeout` and `transaction_timeout` at 0,
and advises against setting them in `postgresql.conf` because that affects
every session. A client can send them as connection parameters, and pgx passes
on any parameter it does not know, so an operator can already write
`?statement_timeout=5s`.

Setting one in code for the whole pool has two costs:

- It would apply to migrations, which use the same pool and may rightly take
  long or wait for a lock.
- PgBouncer
  [rejects startup parameters](https://www.pgbouncer.org/config.html) it does
  not track, unless `ignore_startup_parameters` lists them.

### Behind PgBouncer

- pgx's default mode uses prepared statements, which
  [works in transaction pooling](https://github.com/jackc/pgx/blob/v5.13.0/doc.go#L220)
  from PgBouncer 1.21 while `max_prepared_statements` is above zero. The
  default is 200.
- Session-level advisory locks
  [never work](https://www.pgbouncer.org/features.html) in transaction
  pooling. pulsar's migrations hold one through goose, so they need a direct
  connection or session pooling. authentik documents the same limit for its
  migration lock, and offers
  [a second, direct endpoint](https://github.com/goauthentik/authentik/blob/version/2026.11.1/website/docs/install-config/configuration/configuration.mdx).
- pulsar's other advisory lock, for generating a signing key, is
  transaction-level, so it does not have this limit.

### Telling an operator's value from a default

`pgxpool.ParseConfig` fills in the default and
[deletes the `pool_*` entries](https://github.com/jackc/pgx/blob/v5.13.0/pgxpool/pool.go#L386),
so its result cannot tell whether 4 was asked for. `pgx.ParseConfig`, which
knows nothing of pools, leaves them in `RuntimeParams`. Run that day, this
gave 10 without the parameter and 3 with `pool_max_conns=3`, for both the URL
and the keyword/value form, and kept other `pool_*` parameters:

```go
config, err := pgxpool.ParseConfig(databaseURL)
// ...
// pgxpool.ParseConfig does not say whether the string set
// pool_max_conns; pgx.ParseConfig leaves it among the parameters.
conn, err := pgx.ParseConfig(databaseURL)
// ...
if _, set := conn.RuntimeParams["pool_max_conns"]; !set {
	config.MaxConns = defaultMaxConns
}
```

Searching the string for `pool_max_conns` would be shorter, but a password or
database name can contain it. A separate setting such as
`PULSAR_DATABASE_MAX_CONNS` would give two ways to say one thing.

## What this means for pulsar

This is **a recommendation for the maintainer, not a decision**.

1. **Set one default in code: at most 10 connections**, unless the connection
   string has `pool_max_conns`. The size then no longer depends on the node,
   and matches Zitadel, Coder and ntfy. Nine replicas fit in PostgreSQL's
   usual 97. The number is a convention, not a measurement: a load test would
   be the reason to change it. A pool kept full for two seconds also makes
   `/readyz` answer 503, by design (`internal/server/routes.go`).
   - Put it in one function in `internal/postgres` that opens the pool, used
     by the server and by `keys rotate`, with a test for the string with and
     without the parameter.
2. **Document `pool_*` in `docs/configuration.md`**: that the connection
   string takes them, pulsar's default for `pool_max_conns`, a link to
   pgxpool for the rest, and that replicas times `pool_max_conns` must stay
   below `max_connections` less the reserved ones, with room for other
   clients and for the extra replicas of a rolling update.
3. **Leave lifetime, jitter, idle and minimum connections** at pgx's
   defaults. Latency spikes at the hourly expiry would change this; the
   operator can set jitter in the string meanwhile.
4. **Set no statement or lock timeout in code.** If a query is ever seen to
   run away, bound that request's context rather than the pool.
5. **Say in `docs/operations.md` that PgBouncer must use session pooling**,
   or be bypassed, because of the migration lock.

If the maintainer prefers no code, item 2 alone is a sound smaller step. The
default would then still follow the node's CPU count, and the documentation
should say so.
