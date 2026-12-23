# Server lifecycle: starting and stopping pulsar

Surveyed 2026-12-23. It asks how `run` in `cmd/pulsar/main.go` should start
and stop the server: when migrations run and what the health endpoints
answer meanwhile, whether to drain before shutting down, what a second
signal does, how the connection pool is closed when shutdown times out,
whether `errgroup` would make `run` clearer, and whether the HTTP timeouts
are sound. The answers interact, so they are treated as one design and
checked against Kubernetes's default 30-second grace period. The pool's
settings are in [connection-pool.md](connection-pool.md). #126 decided both, as recommended
below; the text describes pulsar before it.

Read from source: Go 1.27.5 (pulsar pinned 1.27.4 until #121), pgx v5.13.0,
goose v3.30.2, Keycloak 26.8.4, Ory Hydra v26.2.0 and its Helm chart (ory/k8s
v0.65.0), Zitadel v4.23.2 and its chart (zitadel-10.5.0), Dex v2.46.1,
Authelia v4.39.28, authentik 2026.11.1, controller-runtime v0.25.3,
kube-apiserver v1.38.0 and Caddy v2.11.9. Kubernetes and AWS documentation
is as published that day. Anything not confirmed is marked **UNVERIFIED**.
"Measured" means run that day on a scratch copy of pulsar at `452d652`, on
macOS, against PostgreSQL 17.2.

## What pulsar does now

- **Start.** It listens, then migrates and loads its signing keys in the
  background. Until both are done `/livez` answers 200, while `/readyz`, the
  JWK Set and the login and protocol endpoints answer 503
  (`internal/server/routes.go`).
- **Migration lock.** `internal/postgres/postgres.go` gives goose a
  PostgreSQL session advisory lock, retried every second for up to five
  minutes. goose asks for the lock only if migrations are pending.
- **Stop.** SIGINT or SIGTERM cancels the background work, waits for it with
  no time limit, and only then calls `srv.Shutdown` with 10 seconds. The
  listener stays open during that wait.
- **Second signal.** Ignored: `stop` runs only when `run` returns.
- **Pool.** Closed after a clean shutdown; left open when `Shutdown` times
  out, for the process's exit to close.

Serving before migrating dates from commit `3801c92`.
`TestRunWaitsForMigrationLock` and `TestRunStopsWhileWaitingForMigrationLock`
cover it. No test covers a shutdown that times out, or a second signal.

## Findings

### When migrations run

| Provider  | Arrangement                                                                                                                                                                                                                                                                                                                                                                                 |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Keycloak  | Since 26.6.0, listens first when health endpoints are enabled; `--server-async-bootstrap=false` opts out ([upgrade notes](https://github.com/keycloak/keycloak/blob/26.8.4/docs/documentation/upgrading/topics/changes/changes-26_6_0.adoc))                                                                                                                                                |
| Dex       | Migrates while opening its storage, before it listens ([config.go](https://github.com/dexidp/dex/blob/v2.46.1/storage/sql/config.go#L199), [serve.go](https://github.com/dexidp/dex/blob/v2.46.1/cmd/dex/serve.go#L216))                                                                                                                                                                    |
| Authelia  | Migrates in a startup check, before its services run ([root.go](https://github.com/authelia/authelia/blob/v4.39.28/internal/commands/root.go))                                                                                                                                                                                                                                              |
| authentik | Migrates before the server starts, waiting on `pg_advisory_lock` ([migrate.py](https://github.com/goauthentik/authentik/blob/version/2026.11.1/lifecycle/migrate.py#L63))                                                                                                                                                                                                                   |
| Hydra     | Separate `hydra migrate` command. The server's readiness check fails while migrations are pending ([registry_sql.go](https://github.com/ory/hydra/blob/v26.2.0/driver/registry_sql.go#L374)). The chart can run it as a job or an init container; off by default ([values.yaml](https://github.com/ory/k8s/blob/v0.65.0/helm/charts/hydra/values.yaml#L191))                                |
| Zitadel   | Separate `init` and `setup`, or all in one with `start-from-init`; it recommends running them separately ([docs](https://github.com/zitadel/zitadel/blob/v4.23.2/apps/docs/content/self-hosting/manage/updating_scaling.mdx)). The chart uses `pre-install,pre-upgrade` hook jobs ([values.yaml](https://github.com/zitadel/zitadel-charts/blob/zitadel-10.5.0/charts/zitadel/values.yaml)) |

Keycloak moved this year to pulsar's arrangement, and for pulsar's reason.
Its upgrade notes say opening the ports early "resolves problems with
long-running migrations on platforms like Kubernetes where a migration might
otherwise be aborted, leaving the database in a potentially inconsistent
state." Its
[production guide](https://github.com/keycloak/keycloak/blob/26.8.4/docs/guides/server/configuration-production.adoc)
says liveness reports up while readiness reports down.

Kubernetes's guidance supports each arrangement:

- For a slow start, a startup probe whose
  `failureThreshold * periodSeconds` is
  ["long enough to cover the worst case startup time"](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/).
  Migrating before listening would need one longer than the five-minute lock
  wait plus the migration.
- Liveness does not wait for readiness:
  ["Liveness probes do not wait for readiness probes to succeed"](https://kubernetes.io/docs/concepts/workloads/pods/probes/).
  So a replica that waits for the lock survives only if `/livez` answers, as
  it does now, or a startup probe holds liveness back.
- [Init containers](https://kubernetes.io/docs/concepts/workloads/pods/init-containers/)
  can delay the app container, and
  [Argo CD](https://argo-cd.readthedocs.io/en/stable/user-guide/sync-waves/)
  documents running a migration before the main sync. Both need deployment
  configuration.

On ECS, a service behind an ALB replaces a task that fails its health check.
[`healthCheckGracePeriodSeconds`](https://docs.aws.amazon.com/AmazonECS/latest/APIReference/API_CreateService.html)
is how long the scheduler ignores failures after a task starts, and it
defaults to 0. An ALB that checks `/readyz` therefore needs it set above the
longest expected wait, even though pulsar listens at once.

### Draining after SIGTERM

**Kubernetes.** The control plane evaluates removing the Pod from
EndpointSlices at
["the same time as the kubelet is starting graceful shutdown"](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/),
so requests can arrive after SIGTERM. Two things follow:

- Failing readiness is not what takes the Pod out of rotation. Terminating
  endpoints "always have their `ready` status as `false`" (same page), and
  the
  [probes page](https://kubernetes.io/docs/concepts/workloads/pods/probes/)
  says draining on deletion does "not necessarily need a readiness probe".
- The gap is closed by waiting. The
  [EKS guide](https://docs.aws.amazon.com/eks/latest/best-practices/load-balancing.html)
  recommends a preStop hook, with `sleep 10` as its example. pulsar's image
  has no shell, but the native `sleep` action has been stable
  [since Kubernetes 1.34](https://github.com/kubernetes/website/blob/1f2ee104/content/en/docs/reference/command-line-tools-reference/feature-gates/PodLifecycleSleepAction.md).
  Zitadel's image has none either, and its chart
  [suggests that action](https://github.com/zitadel/zitadel-charts/blob/zitadel-10.5.0/charts/zitadel/values.yaml#L1066),
  with 15 seconds as the example.

The preStop hook's time
[counts against the grace period](https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/).

**In-process delays** exist, but mostly off by default. kube-apiserver's
[`--shutdown-delay-duration`](https://github.com/kubernetes/kubernetes/blob/v1.38.0/staging/src/k8s.io/apiserver/pkg/server/options/server_run_options.go#L405)
defaults to 0, and Caddy's
[`shutdown_delay`](https://github.com/caddyserver/caddy/blob/v2.11.9/modules/caddyhttp/app.go#L145)
is unset. Keycloak's
[`--shutdown-delay`](https://www.keycloak.org/server/reverseproxy) defaults
to 1 second. Failing `/readyz` without a delay would do nothing, because
`Shutdown` first closes the listener that would answer the probe.

**ECS with an ALB** needs neither. A task's target group deregistration
happens in
[DEACTIVATING](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-lifecycle-explanation.html),
before STOPPING, the state in which SIGTERM is sent. AWS's
[blog post](https://aws.amazon.com/blogs/containers/graceful-shutdowns-with-ecs/)
says the same, under a 2023 note that parts of it are out of date regarding
Fargate Spot; the order there is **UNVERIFIED**. SIGKILL follows after
[`stopTimeout`](https://docs.aws.amazon.com/AmazonECS/latest/APIReference/API_ContainerDefinition.html),
30 seconds by default.

### A second signal

- [`signal.NotifyContext`](https://pkg.go.dev/os/signal#NotifyContext) says to
  call `stop` as soon as "signals no longer need to be diverted to the
  context". Its example calls it on `ctx.Done()`, with the comment "stop
  receiving signal notifications as soon as possible".
- controller-runtime
  [exits with code 1](https://github.com/kubernetes-sigs/controller-runtime/blob/v0.25.3/pkg/manager/signals/signal.go)
  on a second signal.
- Measured on a small program: with only `defer stop()`, a second SIGTERM
  was ignored. With `context.AfterFunc(ctx, stop)` it ended the process at
  once, with status 143.

This also holds for PID 1 in a container. The kernel does discard a signal
sent to PID 1 while its action is the default, but Go's runtime keeps its own
handler installed after `stop`. That handler
[ends the process itself](https://github.com/golang/go/blob/go1.27.5/src/runtime/signal_unix.go#L992-L995)
when raising the signal does not: "this probably means we're PID 1 immune to
signals with default-terminate", then `exit(128 + int32(sig))`. This was read
in the source and its test, not run in a container.

Kubernetes and ECS send SIGTERM once and then SIGKILL, so the second signal
matters to a person at a terminal.

### Closing the pool after a timed-out shutdown

`pgxpool.Pool.Close`
["Blocks until all connections are returned to pool and closed"](https://github.com/jackc/pgx/blob/v5.13.0/pgxpool/pool.go#L481).
A handler stuck on a query holds its connection, so `Close` waits for it.
Measured, with a handler blocked by a table lock when `Shutdown` timed out:

| Variant                                                   | Result                                                      |
| --------------------------------------------------------- | ----------------------------------------------------------- |
| Now: return without closing the pool                      | `run` returned at 10.0 s, with the handler still blocked    |
| Now, but closing the pool regardless                      | Hung until the 45 s test timeout                            |
| Requests' contexts canceled, then `defer`red `pool.Close` | `run` returned at 10.0 s; request answered 500, pool closed |

`srv.Close` before `pool.Close` is not a general fix. In a handler running an
8-second query, it released `pool.Close` in milliseconds over HTTP/2, for a
GET, and for a POST whose body was read. For an HTTP/1 POST with an unread
body it did not: `pool.Close` waited 7.5 seconds. Canceling a context given
through
[`http.Server.BaseContext`](https://pkg.go.dev/net/http#Server) took
milliseconds in every case.

The present code is correct for a process about to exit. What it lacks is a
single cleanup path: `run` is a function that tests call, and there the pool
leaks.

### `errgroup`

An `errgroup` starts goroutines, cancels a shared context at the first error,
and returns that error once all have ended. `run` builds those three things
from a `WaitGroup`, three channels, a labeled `select` loop and a `serving`
flag. Authelia
[uses errgroup](https://github.com/authelia/authelia/blob/v4.39.28/internal/service/util.go#L31)
for this; Dex uses
[a similar run group](https://github.com/dexidp/dex/blob/v2.46.1/cmd/dex/serve.go#L639).
pulsar already requires `golang.org/x/sync`, for a semaphore in
`internal/registry`, so it adds no module.

A prototype took `run` from 126 to 107 lines of code, with the pool and
signal changes included, and passed `go test -race ./cmd/pulsar` unmodified.
Two behaviors change:

- The listener closes at once on a signal, because `Shutdown` no longer waits
  for the background work.
- `Wait` returns only the first error, where `run` now joins several.

### HTTP timeouts

pulsar sets read header 10 s, read 30 s, write 30 s, idle 120 s.

- Hydra's server library uses
  [5, 5, 10 and 120 seconds](https://github.com/ory/graceful/blob/v0.1.3/http_defaults.go).
  Dex and Zitadel set none on their main servers.
- An ALB's
  [idle timeout](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/edit-load-balancer-attributes.html)
  defaults to 60 seconds, and AWS recommends that the application's be
  larger. 120 is.
- The write timeout exceeds the 10-second shutdown, so a response taking 10
  to 30 seconds would be cut at shutdown. pulsar's handlers bound their own
  waits at 2 seconds (password hashing, the readiness ping) and otherwise
  wait only on the database, so none should take that long.

### The total against 30 seconds

| Step            | Usual        | Worst                                                                   |
| --------------- | ------------ | ----------------------------------------------------------------------- |
| preStop `sleep` | 5 s          | 5 s                                                                     |
| `Shutdown`      | Milliseconds | 10 s                                                                    |
| `pool.Close`    | Milliseconds | About 15 s per connection, in parallel, if the database does not answer |
| Total           | About 5 s    | About 30 s                                                              |

The 15 seconds is pgxpool's
[own limit](https://github.com/jackc/pgx/blob/v5.13.0/pgxpool/pool.go#L328).
A SIGKILL during it loses nothing, since every request has by then
ended or been given up. One case can run longer: goose, interrupted while it
holds the lock and unable to reach the database, retries its unlock for about
a minute. SIGKILL then ends the session, and PostgreSQL releases the lock
with it.

## What this means for pulsar

This is **a recommendation for the maintainer, not a decision**.

1. **Migrations: leave them after the listen.** It needs no probe tuning, is
   tested, and is where Keycloak arrived. In `docs/operations.md`, say to
   probe `/livez` for liveness and `/readyz` for readiness, and to set
   `healthCheckGracePeriodSeconds` on ECS.
   - Migrating before listening is also sound, and simpler: a prototype
     removed about 5 more lines from `run` and 20 from
     `internal/server/routes.go`. Prefer it if the shorter code is worth
     requiring a startup probe of more than five minutes.
   - A separate command suits larger deployments: long migrations, or a
     server role without rights to change the schema. Either would change
     this recommendation.
2. **Draining: no delay in the code.** Document a preStop `sleep` of 5
   seconds for Kubernetes, that a longer one needs a longer
   `terminationGracePeriodSeconds` to keep the worst case inside it, and
   that ECS with an ALB needs none. A platform that sends SIGTERM before it
   stops routing, and has no such hook, would change this.
3. **Second signal: add `context.AfterFunc(ctx, stop)`** and keep
   `defer stop()`.
4. **Pool: `defer pool.Close()`, and cancel requests' contexts first.**
   Deferred calls run last to first, so the order below is enough. Add a test
   that holds a table lock through a shutdown; `postgrestest.Hold` can.
5. **`errgroup`: yes**, in the same change. If reporting every error matters
   more than the shorter code, keep the present form; items 3 and 4 do not
   depend on this one.
6. **HTTP timeouts and the 10-second shutdown: leave them.** A handler that
   legitimately takes longer than 10 seconds would change this.

The core of `run` would be:

```go
ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
defer stop()
// The first signal starts the shutdown; restoring the default behavior
// then lets a second one end the process at once.
context.AfterFunc(ctx, stop)

// ... open the pool, then:
defer pool.Close()

// Canceled before the pool closes, so that a handler that outlasts
// Shutdown gives its connection back.
requestCtx, cancelRequests := context.WithCancel(context.WithoutCancel(ctx))
defer cancelRequests()
// ... srv.BaseContext returns requestCtx.

g, runCtx := errgroup.WithContext(ctx)
g.Go(func() error { /* Serve; nil on http.ErrServerClosed */ })
g.Go(func() error { /* prepare, close(ready), then background work */ })
g.Go(func() error {
	<-runCtx.Done()
	shutdownCtx, cancel := context.WithTimeout(
		context.WithoutCancel(runCtx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	return nil
})
return g.Wait()
```
