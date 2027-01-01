# Operations

How to run pulsar and carry out the tasks it needs. The settings are in
[configuration.md](configuration.md).

## Starting it

pulsar keeps its state in PostgreSQL 18, in a database that must exist. That
is the only major version it supports, because it is the only one its tests,
the conformance suite and the examples run on. pulsar does not check the
server's version.

A database or a `client_secret_hash` made for `v0.1.0` does not work with a
later version: one migration has replaced that version's, and the hash has
another form. Start with an empty database, and make new Client secrets.

It serves at once, and meanwhile applies its migrations and loads its
signing keys, generating the first one if the database holds none.

- Until both are done, `/readyz`, the JWK Set and every protocol endpoint
  and page but discovery and cross-origin preflights answer 503. pulsar
  exits if either fails.
- After that, `/readyz` answers 200 while a ping through its connection
  pool succeeds, and 503 when one fails. `/livez` answers 200 while the
  process serves.
- The Login Session cookie is `Secure`, which browsers keep over plain
  http only on `localhost`.
- It logs its version when it starts listening, and `pulsar version`
  prints it. The image that `make conformance` and `make examples` build
  is stamped with `git describe --tags --always --dirty`. A program from
  `make build` or `go install` reports the version that Go records in it,
  and `go run` reports `(devel)`.

The README's [Quickstart](../README.md#quickstart) starts it on a local
database.

## Deploying it

pulsar has been run in Docker Compose, by `make conformance` and
`make examples`. What this section says of Kubernetes, Amazon ECS and
PgBouncer follows their documentation and has not been tried with pulsar.

**Health checks.** Use `/livez` to decide whether to restart a replica, and
`/readyz` to decide whether to send it traffic. A replica waiting for another
to finish migrating, for up to five minutes, answers `/livez` and not yet
`/readyz`, so a liveness check on `/readyz` would restart one that is rightly
waiting. It would also restart every replica whenever PostgreSQL is
unreachable, which mends nothing.

**Stopping.** On SIGTERM or an interrupt, pulsar stops accepting connections
at once and gives the requests in flight ten seconds to finish. It then
cancels those that remain, closes its connections to the database and exits,
with status 1 if any request was cut short. A second signal ends it at once.

**Kubernetes.** A Pod can be sent requests for a moment after it is told to
stop, since Kubernetes takes it out of its Services' endpoints
[while it is already shutting down](https://kubernetes.io/docs/concepts/workloads/pods/pod-termination/).
Have a `preStop` hook wait 5 seconds first. The `sleep` action does it without
a shell, which pulsar's image does not have, and is
[stable since Kubernetes 1.34](https://github.com/kubernetes/website/blob/1f2ee104/content/en/docs/reference/command-line-tools-reference/feature-gates/PodLifecycleSleepAction.md):

```yaml
lifecycle:
  preStop:
    sleep:
      seconds: 5
```

The hook's time
[counts against `terminationGracePeriodSeconds`](https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/),
30 seconds by default. The hook, the ten seconds for requests and up to about
15 to close connections to a database that does not answer just fit in it, so
raise it if the hook waits longer. A replica that loses the database while it
migrates may take about a minute to stop; nothing is lost if it is killed
first, since PostgreSQL releases the migration lock when the connection ends.

**Amazon ECS.** With a load balancer that checks `/readyz`, set the service's
[`healthCheckGracePeriodSeconds`](https://docs.aws.amazon.com/AmazonECS/latest/APIReference/API_CreateService.html)
above the longest start you expect, migrations included. It defaults to 0, and
ECS would replace a task that is still waiting to migrate. No wait before
stopping is needed: ECS deregisters the task from its target group
[before it sends SIGTERM](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task-lifecycle-explanation.html).

**PgBouncer.** Use session pooling, or connect to PostgreSQL directly.
Migrations hold a session-level advisory lock, which
[transaction pooling does not support](https://www.pgbouncer.org/features.html).

**TLS.** pulsar does not send `Strict-Transport-Security`, because the policy
covers every port of the host. Whoever terminates TLS for the host should send
it. pulsar's checks against cross-site form submissions rely on it in a browser
that sends no `Sec-Fetch-Site`, since they cannot then tell `http` from `https`
on the same host. Where pulsar serves TLS itself, it leaves the key exchange to
Go's defaults, which include the post-quantum hybrid X25519MLKEM768, so there
is nothing to set for it.

## Logs

pulsar logs to standard output, one JSON object a line, with `time`, `level`
and `msg`. `msg` is constant for each kind of line but those `net/http` writes,
so lines can be counted by it, and what varies is in the other members. What
stops pulsar is printed on standard error, as text.

**Security events.** Each is logged once it has happened: a change that
PostgreSQL did not record is logged as an error instead.

| `msg`                          | `level` | When                                                                                                                                          | Other members                                         |
| ------------------------------ | ------- | --------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------- |
| `authorization code replayed`  | `WARN`  | A Client sent a code that was used up, with the code's own parameters; every token issued from the code, if any, is revoked                   | `client_id`, `subject`                                |
| `refresh token reused`         | `WARN`  | A Client sent a refresh token it had redeemed, of a Refresh Token Family still in force, which is now revoked                                 | `client_id`, `subject`                                |
| `client authentication failed` | `WARN`  | A request to the token or revocation endpoint got `invalid_client`                                                                            | `client_id`, `auth_method`, `endpoint`                |
| `login failed`                 | `WARN`  | The password was wrong, or no End-User has the username                                                                                       | `subject`                                             |
| `login throttled`              | `WARN`  | A login came too soon after five or more without a success; its password was not checked                                                      | `subject`, `wait_seconds`                             |
| `cross-origin form refused`    | `WARN`  | A page of another origin submitted the login, consent or logout form                                                                          | `path`                                                |
| `login succeeded`              | `INFO`  | A Login Session started                                                                                                                       | `subject`                                             |
| `logged out`                   | `INFO`  | The End-User confirmed a logout, and their Login Session ended                                                                                | `subject`                                             |
| `consent allowed`              | `INFO`  | The End-User allowed a request on the consent page; a request that an earlier Consent covers logs nothing                                     | `client_id`, `subject`, `scopes`                      |
| `consent denied`               | `INFO`  | A request was denied on the consent page                                                                                                      | `client_id`, `subject`, `scopes`                      |
| `tokens issued`                | `INFO`  | The token endpoint issued an access token, and what the grant gives with it                                                                   | `grant_type`, `client_id`, `subject`, `scopes`, `jti` |
| `access token revoked`         | `INFO`  | A Client revoked an access token that was not yet revoked                                                                                     | `client_id`, `subject`, `scopes`, `jti`               |
| `refresh token revoked`        | `INFO`  | A Client revoked a refresh token, and with it a Refresh Token Family that was not yet revoked                                                 | `client_id`, `subject`, `scopes`                      |
| `signing key changed`          | `INFO`  | At a reload, this replica signs with another key than at the one before; the key took over up to a minute earlier, when its time to sign came | `kid`                                                 |

The first two can mean that a code or a refresh token was stolen. A Client
that sends a request again, because it never got the answer, causes them too. A
code is used up by a redemption or by a `code_verifier` that does not match, so
the first can also mean that someone tried the code without its verifier. It is
logged for each replay until the code's record is deleted.

- `client_id` is the registered Client that the request's credentials name, or
  else the `client_id` in its body. It is left out if neither names one.
  Credentials that cannot be read, an assertion without its type, and an
  assertion beside another method name none.
- `subject` is the End-User's Subject, never the username. It is left out of
  `login failed` and `login throttled` if no End-User has the username, of
  `tokens issued` for a machine Client, and of `consent denied` if no one was
  signed in any more. There it is whoever was signed in when the answer came.
- `auth_method` is the method the request tried, as the registry names it:
  `client_secret_basic` for an `Authorization` header of any scheme,
  `private_key_jwt` for an assertion, even beside another method, and `none`
  for a request without credentials.
- `scopes` and `jti` are the access token's, but for a consent, whose
  `scopes` are those the page asked about, and `refresh token revoked`, whose
  `scopes` are the family's.

**Other lines.** At `INFO`: `listening`, `migrated`, `signing keys loaded`, with
the `kid` pulsar starts signing with, `shutting down`, and, from
`pulsar keys rotate`, `signing key stored`. At `ERROR`: what failed for a reason
of pulsar's own while it served a request, reloaded the signing keys or ran the
periodic deletion, with an `error`; and what `net/http` reports of a
connection, in `msg`, which can hold the address of the peer. A request whose
sender disconnects while it waits for PostgreSQL is among the first, although
nothing of pulsar's failed: its `error` ends in `context canceled`.

**What is not logged.** No line holds a code, a token, a password, a Client
secret or assertion, a cookie, a `code_verifier`, a `state`, a `nonce`, or a
username as typed, which may be a password typed into the wrong field. pulsar
keeps no access log. A proxy in front of it that does should leave out every
query: the authorization endpoint and the login and consent pages have `state`
and `nonce` in theirs, and the logout endpoint an ID token. So should a
Client's proxy at its redirect URIs, whose query holds the code.

## Rotating the signing key

Rotate the signing key at least once a year. NIST SP 800-57 Part 1 gives a
private signature key one to three years.

`pulsar keys rotate` stores a new signing key and exits. It reads the same
environment as the server.

```sh
# The same environment as the server's, PULSAR_SECRET included.
PULSAR_ISSUER=http://localhost:8080 \
  PULSAR_DATABASE_URL='postgres://localhost:5432/pulsar?sslmode=disable' \
  PULSAR_REGISTRY=conformance/registry.json \
  go run ./cmd/pulsar keys rotate
```

The new key is published before it signs, and the old one stays published
until every token it signed has expired:

| When, after the key is stored | What happens                                                                                                                 |
| ----------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| Within 1 minute               | Every replica publishes the new key in its JWK Set, at its next reload                                                       |
| 2 minutes                     | Every replica signs with the new key: one reload interval plus the JWK Set's one-minute cache                                |
| 13 minutes                    | The old key leaves the JWK Set, at each replica's next reload: the ten-minute token lifetime plus a reload interval, after 2 |
| 10 hours and 3 minutes        | pulsar stops accepting `id_token_hint`s the old key signed at logout ([behavior.md](behavior.md#logout))                     |

So, provided every replica reloads on time and Clients honor
`Cache-Control`, every replica, and every JWK Set a Client has cached, has
the new key before it signs anything.

- Run it on a host whose clock agrees with the replicas'.
- It refuses a database pulsar has never started against, and a
  `PULSAR_SECRET` other than the one the keys are stored under.
- It does not revoke a key. A leaked key stays in the JWK Set, so Clients
  accept tokens signed with it for at least 13 minutes after a rotation,
  and pulsar accepts `id_token_hint`s signed with it for 10 hours and 3
  minutes. To remove a leaked key at once, follow the steps
  [below](#replacing-pulsar_secret), with the secret unchanged if it did not
  leak.

## Replacing PULSAR_SECRET

If only the setting changes, pulsar cannot decrypt its signing keys and exits,
and `pulsar keys rotate` refuses for the same reason. Replace the keys with the
secret. Whoever has the old secret and a copy of the `signing_keys` table, a
backup included, has the private keys, so encrypting the same keys again would
not end a leak ([research](research/secret-rotation.md)).

1. Stop every pulsar that uses the database. One left running goes on
   publishing the old key and signing with it.
2. Delete the signing keys: `DELETE FROM signing_keys;`.
3. Start pulsar with a new `PULSAR_SECRET`. It generates a key.

What it costs:

- Every access token and ID token already issued stops working, at most ten
  minutes before it would have expired.
- Refresh tokens, Login Sessions and Consents are kept, so a Client with a
  refresh token gets new tokens by itself.
- A logout request whose `id_token_hint` is an old ID token gets an error
  page, until the Client has a new one.
- The counts of failed logins start again.

After a leak, also:

- Restart the Resource Servers and the Clients. Some libraries fetch the JWK
  Set again only when no key they hold verifies a token, and so go on accepting
  the old key.
- Change the database's password if the environment is what leaked, since
  `PULSAR_DATABASE_URL` is in it too.

To replace the secret on a schedule, follow the same steps when a short outage
is acceptable.

## Making a Client secret

`pulsar client-secret` generates a Client secret and prints it with its
hash, so that the secret is generated by the authorization server, as
RFC 6819 §5.1.4.2.2 has it. The secret is 256 bits from `crypto/rand` in
unpadded base64url, which needs no escaping in `client_secret_basic`, and
guessing cannot find it (RFC 6749 §10.10).

```sh
go run ./cmd/pulsar client-secret
# {"client_secret":"…","client_secret_hash":"sha256:…"}
```

The command reads no configuration, and the secret is shown only in its
output: give `client_secret` to the Client and copy `client_secret_hash`
into the registry.

The hash is a plain SHA-256, which protects a secret only because the secret
cannot be guessed. So pulsar accepts only a secret of the command's form
([behavior.md](behavior.md#token-endpoint)). It cannot tell whether the 32
bytes are random, so do not make one by hand
([ADR 0008](adr/0008-client-secrets-hashed-with-sha-256.md)).

## Hashing a password

pulsar has no command for End-User passwords. The `argon2` command of
Argon2's reference implementation
([phc-winner-argon2](https://github.com/P-H-C/phc-winner-argon2)) prints a
password's hash:

```sh
# 2 passes over 32 MiB, one lane: above OWASP's minimum for Argon2id.
read -rs password && printf %s "$password" | argon2 "$(openssl rand -hex 16)" -id -t 2 -m 15 -p 1 -e
```
