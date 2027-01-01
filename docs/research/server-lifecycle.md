---
checked: 2026-12-23
decides:
  - cmd/pulsar/main.go
  - docs/operations.md
---

# Server lifecycle: starting and stopping pulsar

Surveyed 2026-12-23. It asks how `run` in `cmd/pulsar/main.go` should start
and stop the server: when migrations run, whether to drain before shutting
down, what a second signal does, how the connection pool is closed when
shutdown times out, whether `errgroup` would make `run` clearer, and whether
the HTTP timeouts are sound. The pool's settings are in
[connection-pool.md](connection-pool.md).

The answer, which #126 carried out:

1. Migrations run after the listen, as they did. `/livez` answers meanwhile,
   and `/readyz` answers 503.
2. The code does not wait before it stops listening. `docs/operations.md` has
   a `preStop` sleep for Kubernetes and says that ECS with an ALB needs none.
3. A second signal ends the process, by `context.AfterFunc(ctx, stop)`.
4. The pool is always closed, after the requests' contexts are canceled.
5. `run` uses `errgroup`.
6. The HTTP timeouts and the 10-second shutdown stay.

Read from source: Go 1.27.5, pgx v5.13.0, goose v3.30.2, Keycloak 26.8.4, Ory
Hydra v26.2.0 and its Helm chart (ory/k8s v0.65.0), Zitadel v4.23.2 and its
chart (zitadel-10.5.0), Dex v2.46.1, Authelia v4.39.28, authentik 2026.11.1,
controller-runtime v0.25.3, kube-apiserver v1.38.0 and Caddy v2.11.9.
Kubernetes and AWS documentation is as published that day. Anything not
confirmed is marked **UNVERIFIED**. "Measured" means run that day on a scratch
copy of pulsar at `452d652`, on macOS, against PostgreSQL 17.2.

## When migrations run

| Provider  | Arrangement                                                                                                                                                                                                                                                                                                                                                  |
| --------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Keycloak  | Since 26.6.0, listens first when health endpoints are enabled; `--server-async-bootstrap=false` opts out ([upgrade notes](https://github.com/keycloak/keycloak/blob/26.8.4/docs/documentation/upgrading/topics/changes/changes-26_6_0.adoc))                                                                                                                 |
| Dex       | Migrates while opening its storage, before it listens ([config.go](https://github.com/dexidp/dex/blob/v2.46.1/storage/sql/config.go#L199), [serve.go](https://github.com/dexidp/dex/blob/v2.46.1/cmd/dex/serve.go#L216))                                                                                                                                     |
| Authelia  | Migrates in a startup check, before its services run ([root.go](https://github.com/authelia/authelia/blob/v4.39.28/internal/commands/root.go))                                                                                                                                                                                                               |
| authentik | Migrates before the server starts, waiting on `pg_advisory_lock` ([migrate.py](https://github.com/goauthentik/authentik/blob/version/2026.11.1/lifecycle/migrate.py#L63))                                                                                                                                                                                    |
| Hydra     | Separate `hydra migrate` command. The server's readiness check fails while migrations are pending ([registry_sql.go](https://github.com/ory/hydra/blob/v26.2.0/driver/registry_sql.go#L374)). The chart can run it as a job or an init container; off by default ([values.yaml](https://github.com/ory/k8s/blob/v0.65.0/helm/charts/hydra/values.yaml#L191)) |
| Zitadel   | Separate `init` and `setup`, or all in one with `start-from-init`; it recommends running them separately ([docs](https://github.com/zitadel/zitadel/blob/v4.23.2/apps/docs/content/self-hosting/manage/updating_scaling.mdx))                                                                                                                                |

Keycloak moved in 26.6.0 to pulsar's arrangement, and for pulsar's reason.
Its upgrade notes say opening the ports early "resolves problems with
long-running migrations on platforms like Kubernetes where a migration might
otherwise be aborted, leaving the database in a potentially inconsistent
state."

Migrating before listening would need a startup probe
["long enough to cover the worst case startup time"](https://kubernetes.io/docs/tasks/configure-pod-container/configure-liveness-readiness-startup-probes/):
longer than the five-minute wait for another replica's migration lock plus the
migration.
["Liveness probes do not wait for readiness probes to succeed"](https://kubernetes.io/docs/concepts/workloads/pods/probes/),
so a replica that waits for the lock survives only if `/livez` answers, as it
does, or a startup probe holds liveness back.

On ECS, a service behind an ALB replaces a task that fails its health check.
[`healthCheckGracePeriodSeconds`](https://docs.aws.amazon.com/AmazonECS/latest/APIReference/API_CreateService.html)
is how long the scheduler ignores failures after a task starts, and it
defaults to 0. An ALB that checks `/readyz` therefore needs it set above the
longest expected wait, even though pulsar listens at once.

## Draining after SIGTERM

**Kubernetes.** The control plane evaluates removing the Pod from
EndpointSlices at
["the same time as the kubelet is starting graceful shutdown"](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/),
so requests can arrive after SIGTERM. Two things follow:

- Failing readiness is not what takes the Pod out of rotation. Terminating
  endpoints "always have their `ready` status as `false`" (same page).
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
before STOPPING, the state in which SIGTERM is sent. For Fargate Spot the
order is **UNVERIFIED**. SIGKILL follows after
[`stopTimeout`](https://docs.aws.amazon.com/AmazonECS/latest/APIReference/API_ContainerDefinition.html),
30 seconds by default.

## A second signal

[`signal.NotifyContext`](https://pkg.go.dev/os/signal#NotifyContext) says to
call `stop` as soon as "signals no longer need to be diverted to the
context". Measured on a small program: with only `defer stop()`, a second
SIGTERM was ignored; with `context.AfterFunc(ctx, stop)` it ended the process
at once, with status 143. controller-runtime also
[exits with code 1](https://github.com/kubernetes-sigs/controller-runtime/blob/v0.25.3/pkg/manager/signals/signal.go)
on a second signal.

This also holds for PID 1 in a container, where the kernel discards a signal
whose action is the default: Go's runtime keeps its own handler installed
after `stop`, and that handler
[ends the process itself](https://github.com/golang/go/blob/go1.27.5/src/runtime/signal_unix.go#L992-L995)
when raising the signal does not. This was read in the source and its test,
not run in a container. Kubernetes and ECS send SIGTERM once and then SIGKILL,
so the second signal matters to a person at a terminal.

## Closing the pool after a timed-out shutdown

`pgxpool.Pool.Close`
["Blocks until all connections are returned to pool and closed"](https://github.com/jackc/pgx/blob/v5.13.0/pgxpool/pool.go#L481).
A handler stuck on a query holds its connection, so `Close` waits for it.
Measured, with a handler blocked by a table lock when `Shutdown` timed out:

| Variant                                                   | Result                                                      |
| --------------------------------------------------------- | ----------------------------------------------------------- |
| Return without closing the pool, as pulsar did            | `run` returned at 10.0 s, with the handler still blocked    |
| The same, but closing the pool regardless                 | Hung until the 45 s test timeout                            |
| Requests' contexts canceled, then `defer`red `pool.Close` | `run` returned at 10.0 s; request answered 500, pool closed |

`srv.Close` before `pool.Close` is not a general fix: for an HTTP/1 POST with
an unread body, `pool.Close` waited 7.5 seconds for an 8-second query.
Canceling a context given through
[`http.Server.BaseContext`](https://pkg.go.dev/net/http#Server) took
milliseconds in every case tried.

## `errgroup`

An `errgroup` starts goroutines, cancels a shared context at the first error,
and returns that error once all have ended. `run` built those three things
from a `WaitGroup`, three channels, a labeled `select` loop and a flag.
Authelia
[uses errgroup](https://github.com/authelia/authelia/blob/v4.39.28/internal/service/util.go#L31)
for this; Dex uses
[a similar run group](https://github.com/dexidp/dex/blob/v2.46.1/cmd/dex/serve.go#L639).
pulsar already required `golang.org/x/sync`, for a semaphore in
`internal/registry`, so it added no module. Two behaviors changed with it:

- The listener closes at once on a signal, because `Shutdown` no longer waits
  for the background work.
- `Wait` returns only the first error, where `run` had joined several.

## HTTP timeouts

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

## The total against 30 seconds

Kubernetes's default grace period is 30 seconds.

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

## Rejected, and what would change this

- **Migrating before listening** is also sound, and simpler. It needs a
  startup probe of more than five minutes.
- **A separate migration command** suits larger deployments: long migrations,
  or a server role without rights to change the schema. Either would bring it
  back.
- **A delay in the code before shutdown.** A platform that sends SIGTERM
  before it stops routing, and has no hook like `preStop`, would call for it.
- **Other HTTP timeouts, or a longer shutdown.** A handler that legitimately
  takes longer than 10 seconds would change this.
