---
checked: 2026-12-23
decides:
  - docs/adr/0004-postgresql-is-the-only-shared-state.md
  - internal/postgres/migrations/00001_schema.sql
  - docs/operations.md
watches: postgres, pgx
---

# PostgreSQL: concurrency, schema and versions

Surveyed 2026-12-23. It asks whether pulsar uses PostgreSQL as current
practice recommends: how a thing that may be used once is consumed when two
requests race, how expired rows are deleted, how the schema and migrations are
written, how races are tested, and which PostgreSQL versions to support.
[ADR 0004](../adr/0004-postgresql-is-the-only-shared-state.md) makes
PostgreSQL the only state replicas share, so its locks are the only thing
that orders two requests.

The answer: Read Committed with conditional statements, and one row lock per
refresh token family, is what PostgreSQL documents and what the closest
providers do, so codes, refresh tokens, assertions, counters and keys stayed
as they were. #122 separated creating, changing and extending a Login Session,
and made the periodic deletions skip locked rows; #129 combined the migrations
into one and gave each race a deterministic test; #121 chose to support one
major version, 18.

pulsar was read at commit `452d652`, before those changes. PostgreSQL's
documentation was read at version 17, the one pulsar tested then, and at 19
where that is said. Read from source: Keycloak 26.8.4, Ory Hydra
v26.2.0, Zitadel v4.23.2, Dex v2.46.1, Authelia v4.39.28, authentik 2026.11.1,
Ory Kratos v26.2.0, scs v2.9.0 and its master at `ed2e923`, Django 6.1.4,
Spring Session 4.2.0, connect-pg-simple v10.0.0 and express-session v1.18.2.
Anything not confirmed is marked **UNVERIFIED**. Pool settings and timeouts
are in [connection-pool.md](connection-pool.md); how long used codes and
tokens are kept is in [refresh-tokens.md](refresh-tokens.md).

## How pulsar settles each race

| Thing                    | How a race is settled                                                                                                                                                                    |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Authorization code       | One `UPDATE … WHERE … NOT redeemed RETURNING`, in the transaction that inserts the tokens                                                                                                |
| Refresh token            | The family's row is locked `FOR NO KEY UPDATE`, then `UPDATE … AND NOT used`; no row updated means reuse, and the family is revoked                                                      |
| Client assertion's `jti` | `INSERT … ON CONFLICT DO UPDATE … WHERE` the stored one has expired; no row affected means a replay. Since #122 one is deleted a minute after it expires, not at once                    |
| Failed logins            | `INSERT … ON CONFLICT DO UPDATE` that changes nothing, to create or lock the row, then an update in the same transaction                                                                 |
| First signing key        | `pg_advisory_xact_lock`, then a second look, then the insert                                                                                                                             |
| Signing key rotation     | A plain insert; two at once store two valid keys                                                                                                                                         |
| Consent                  | One upsert that merges the arrays                                                                                                                                                        |
| Login Session            | Since #122, a statement each: an insert at a login; an update of the data where the version is the one read; an update of the expiry alone. No row updated means it has ended or changed |
| Expired rows             | A `DELETE` for each table every 15 minutes, on every replica, which since #122 skips locked rows; endpoints check the expiry themselves and never rely on the deletion                   |

## Consuming a thing once

### What PostgreSQL promises

[Read Committed](https://www.postgresql.org/docs/17/transaction-iso.html) is
the default. When an `UPDATE` finds its row locked by another transaction, it
"will wait for the first updating transaction to commit or roll back", and
then "The search condition of the command (the WHERE clause) is re-evaluated
to see if the updated version of the row still matches the search condition."
So of two statements that each say `UPDATE … SET used = true WHERE … AND NOT
used`, exactly one changes the row. No stronger isolation level is needed.

[`INSERT`](https://www.postgresql.org/docs/17/sql-insert.html) with
`ON CONFLICT DO UPDATE` "guarantees an atomic INSERT or UPDATE outcome", and
rows are locked even when its `WHERE` is not satisfied. `DO NOTHING` neither
returns nor locks the conflicting row.

Two limits follow. A condition protects only a row that exists: an `UPDATE`
that revokes a family cannot see a token another transaction has inserted and
not committed, so inserting and revoking must lock a common row. And under
Repeatable Read or Serializable the waiting statement fails instead:
"Applications using this level must be prepared to retry transactions due to
serialization failures."

### What other providers do

| Thing             | Provider  | Mechanism                                                                                                                                                                                                                                                                                                                                                         |
| ----------------- | --------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Code              | Authelia  | [`UPDATE … SET active = FALSE … AND active = TRUE`](https://github.com/authelia/authelia/blob/v4.39.28/internal/storage/sql_provider_queries.go)                                                                                                                                                                                                                  |
| Code              | Dex       | [Deletes the row](https://github.com/dexidp/dex/blob/v2.46.1/server/grants/authcode.go) and checks the count; a comment calls it "the atomic single-use gate"                                                                                                                                                                                                     |
| Refresh token     | authentik | [`lock_family`](https://github.com/goauthentik/authentik/blob/version/2026.11.1/authentik/providers/oauth2/models.py) takes an advisory transaction lock, because "an UPDATE can't see a token inserted by a concurrent transaction which hasn't committed yet"; then a conditional update                                                                        |
| Refresh token     | Keycloak  | [A lock keyed by session and token](https://github.com/keycloak/keycloak/blob/26.8.4/services/src/main/java/org/keycloak/protocol/oidc/refresh/AbstractRefreshTokenProvider.java), waited for with a backoff                                                                                                                                                      |
| Refresh token     | Dex       | [Serializable transactions](https://github.com/dexidp/dex/blob/v2.46.1/storage/sql/sql.go)                                                                                                                                                                                                                                                                        |
| Assertion's `jti` | Keycloak  | [`insertIfAbsentOrExpiredSingleUseObject`](https://github.com/keycloak/keycloak/blob/26.8.4/model/jpa/src/main/java/org/keycloak/singleobject/jpa/SingleUseObjectEntity.java): the same statement as pulsar's                                                                                                                                                     |
| Assertion's `jti` | Hydra     | [Deletes expired ones, then inserts](https://github.com/ory/hydra/blob/v26.2.0/persistence/sql/persister_oauth2.go); a unique violation is a replay                                                                                                                                                                                                               |
| Failed logins     | Keycloak  | [Inserts with `DO NOTHING`, then selects for update, up to five times](https://github.com/keycloak/keycloak/blob/26.8.4/model/jpa/src/main/java/org/keycloak/loginfailures/jpa/JpaUserLoginFailureProvider.java), since "INSERT ON CONFLICT DO NOTHING does not lock the conflicting row"; pulsar's no-op `DO UPDATE` locks it in one statement and needs no loop |
| Signing keys      | Dex       | [Generates the key first, then checks again in a transaction](https://github.com/dexidp/dex/blob/v2.46.1/server/signer/rotation.go)                                                                                                                                                                                                                               |
| Event sequence    | Zitadel   | [`FOR NO KEY UPDATE`](https://github.com/zitadel/zitadel/blob/v4.23.2/internal/eventstore/v3/sequences_query.sql) on the latest events                                                                                                                                                                                                                            |

All five of pulsar's transactions name Read Committed explicitly. An expired
assertion is deleted only after a margin, since each replica compares with its
own clock.

[PostgreSQL 19](https://www.postgresql.org/docs/19/release-19.html) adds `ON
CONFLICT DO SELECT`, which would replace the no-op update for failed logins
once 19 is the oldest version supported. Whether sqlc accepts it is
**UNVERIFIED**.

## Login sessions

A session differs from a code: it is written many times, and may be ended by
one request while another is still using it. A store has to answer two
questions.

**May a save create the row?** An upsert cannot tell a new session from one
that has been ended.

- Every SQL store in scs v2.9.0 upserts, for example
  [pgxstore](https://github.com/alexedwards/scs/blob/v2.9.0/pgxstore/pgxstore.go),
  and master still does. The `Store` interface has one `Commit` for new and
  existing sessions, so a store is not told which it has.
- Django [forces an insert for a new session and an update for a loaded
  one](https://github.com/django/django/blob/6.1.4/django/contrib/sessions/backends/db.py).
  When the update finds no row, its
  [middleware](https://github.com/django/django/blob/6.1.4/django/contrib/sessions/middleware.py)
  answers 400: "The request's session was deleted before the request
  completed. The user may have logged out in a concurrent request, for
  example."
- Spring Session
  [inserts if the session is new and otherwise updates](https://github.com/spring-projects/spring-session/blob/4.2.0/spring-session-jdbc/src/main/java/org/springframework/session/jdbc/JdbcIndexedSessionRepository.java).

**What does a save write?** Writing all the data back also writes back values
another request has since changed.

- express-session warns of its
  [`resave`](https://github.com/expressjs/session/blob/v1.18.2/README.md)
  option: "changes made to the session in one request may get overwritten when
  the other request ends, even if it made no changes".
- authentik
  [updates only the expiry](https://github.com/goauthentik/authentik/blob/version/2026.11.1/authentik/core/sessions.py)
  when nothing else changed: "A full save writes back the data loaded at the
  start of the request, which erases anything a concurrent request saved in
  the meantime". No row updated is an error. Kratos and connect-pg-simple's
  [`touch`](https://github.com/voxpelli/node-connect-pg-simple/blob/v10.0.0/index.js)
  also extend a session by updating its expiry alone.
- Keycloak gives its persistent sessions a
  [`@Version` column](https://github.com/keycloak/keycloak/blob/26.8.4/model/jpa/src/main/java/org/keycloak/models/jpa/session/PersistentUserSessionEntity.java),
  the usual optimistic lock.

So pulsar inserts a new or renewed token and updates a stored one, and treats
no row updated as a session that has ended. When no value changed it updates
only the expiry; when one did, it also matches a version column, so that two
requests cannot both win. The save that removes a login or consent answer is
then its atomic claim, and must succeed before the code is sent. Authelia
[claims such an answer](https://github.com/authelia/authelia/blob/v4.39.28/internal/storage/sql_provider_queries.go)
with `SET granted = TRUE … AND granted = FALSE` and requires one row; Dex
[deletes the authorization request](https://github.com/dexidp/dex/blob/v2.46.1/server/authflow/response.go)
when it answers.

This keeps scs. scs marks every loaded session as modified when
[`IdleTimeout` is set](https://github.com/alexedwards/scs/blob/v2.9.0/data.go),
so a store under it cannot then tell a changed session from an extended one;
pulsar leaves it unset, and its own store enforces the idle limit
(`internal/login/store.go`).

## Deleting expired rows

| Project   | Every      | How                                                                                                                                                                                                                |
| --------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Dex       | 5 minutes  | [Plain `DELETE`](https://github.com/dexidp/dex/blob/v2.46.1/server/server.go)                                                                                                                                      |
| scs       | 5 minutes  | [Plain `DELETE`](https://github.com/alexedwards/scs/blob/v2.9.0/pgxstore/pgxstore.go)                                                                                                                              |
| Spring    | 1 minute   | Plain `DELETE`                                                                                                                                                                                                     |
| Keycloak  | 10 minutes | [Rounds of 128 rows by default](https://github.com/keycloak/keycloak/blob/26.8.4/model/jpa/src/main/java/org/keycloak/expiration/jpa/ExpirationTaskBuilder.java)                                                   |
| authentik | Scheduled  | [Batches of 1,000 with `SKIP LOCKED`](https://github.com/goauthentik/authentik/blob/version/2026.11.1/authentik/lib/utils/db.py): locked rows "are skipped and may need a later cleanup run"; it requires an index |
| Ory Hydra | By command | Batches, through its `janitor`                                                                                                                                                                                     |

**Locks.** A `DELETE` of several rows locks them one by one, in the order the
plan finds them. Two such statements that reach the same rows by different
indexes can each hold a row the other wants. PostgreSQL then
[aborts one of them](https://www.postgresql.org/docs/17/explicit-locking.html);
which one "is difficult to predict and should not be relied upon". Its advice
is, first, to "acquire locks on multiple objects in a consistent order", and
otherwise to retry.

`DELETE` has no `ORDER BY`, so a consistent order needs a locking subquery in
every statement involved. `SKIP LOCKED` in the periodic one is less: it never
waits for a row lock on that table, so it cannot be part of such a cycle
there, and no other statement changes. (Rows a foreign key's cascade deletes
are still waited for; whoever locks those must lock the parent first, as
pulsar's refresh does.) The documentation supports the use with a
caution. [`SELECT`](https://www.postgresql.org/docs/17/sql-select.html) says
skipping "provides an inconsistent view of the data, so this is not suitable
for general purpose work", and
[`UPDATE`](https://www.postgresql.org/docs/17/sql-update.html) says it "can be
added to the CTE to prevent multiple commands from updating the same row",
with a final pass without it so "that no matching rows were overlooked". A
job that runs again in 15 minutes, for rows that no longer count, is that
final pass. authentik is the precedent. This form, run in a trial
beside another `DELETE` of several rows of the same table, did not deadlock:

```sql
WITH due AS MATERIALIZED (
  SELECT jti FROM access_tokens WHERE expiry <= @now FOR UPDATE SKIP LOCKED
)
DELETE FROM access_tokens a USING due WHERE a.jti = due.jti;
```

Every periodic deletion in pulsar has had this form since #122. It matters
most for `access_tokens`, the one table where two statements each delete
several rows; the same form for every table also keeps replicas from waiting
for each other.

**No batches.** They are for size. On a table shaped like `login_sessions`,
with 20,000 live rows, on PostgreSQL 17.2 on a laptop, one run each, a plain
`DELETE` took 33 ms for 10,000 expired rows, 26 ms for 100,000 and 2.7 s for
1,000,000. pulsar would need about a thousand expiries a second to reach the
last figure in 15 minutes.

**No autovacuum settings.** These tables gain and lose rows at about the same
rate. This is inference, not a measurement.

## Schema

| Choice in pulsar                      | What the sources say                                                                                                                                                                                  |
| ------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `text`, no `varchar(n)`               | [PostgreSQL](https://www.postgresql.org/docs/17/datatype-character.html): "There is no performance difference among these three types", and `text` or `varchar` "should be used instead" of `char(n)` |
| `timestamptz`; identity, not `serial` | Both advised by the PostgreSQL wiki's [Don't Do This](https://wiki.postgresql.org/wiki/Don%27t_Do_This)                                                                                               |
| `bytea` for SHA-256 hashes            | Its natural type; Authelia and Hydra store text signatures                                                                                                                                            |
| `NOT NULL` on all columns             | [PostgreSQL](https://www.postgresql.org/docs/17/ddl-constraints.html): "the majority of columns should be marked not null"                                                                            |
| One foreign key, with an index        | The same page says indexing the referencing columns "is often a good idea"; [GitLab](https://docs.gitlab.com/development/migration_style_guide/) adds a key wherever a table references another       |
| No `CHECK`                            | No source read requires one                                                                                                                                                                           |
| An index on each expiry and code hash | Each is used by a query, a deletion or the cascade                                                                                                                                                    |

The foreign keys that are absent are absent for a reason. Clients and End-Users
live in a file ([ADR 0001](../adr/0001-clients-and-end-users-from-a-static-file.md)),
so there is no table to reference. Access tokens and refresh token families
carry the code's hash, but may outlive the code's row; a cascade would delete
the record of a token that is still valid.

## Migrations

- **No Down migrations.** Practice is divided. Keycloak
  [does not support rolling back](https://www.keycloak.org/docs/latest/upgrading/index.html)
  database changes and says to restore a backup, authentik does not support
  downgrading, and Dex's migrations have no down. Authelia ships both
  directions. GitLab
  [requires](https://docs.gitlab.com/development/migration_style_guide/)
  reversible migrations and tests them in CI, but in production uses "a
  roll-forward strategy". pulsar had Down sections that no test ran. #129
  removed them, which is less to maintain than testing them.
- **One migration, until the first deployment.** GitLab
  [squashes](https://docs.gitlab.com/development/database/migration_squashing/)
  "multiple database migrations into a single schema definition" at releases
  every upgrade must pass through. pulsar is deployed nowhere, so any time
  before its first deployment is such a point. #129 combined its 15 migrations
  into one, without the column defaults and the nullable column that existed
  only so that an older release could keep running beside a newer one. After a
  deployment, only add migrations.

## Testing races

An interleaving is deterministic when the test holds one side at a known
point and sees that the other has arrived.

- PostgreSQL's own
  [isolation tests](https://github.com/postgres/postgres/blob/REL_17_STABLE/src/test/isolation/README)
  name the steps of each session and list the orders to run. A step counts as
  blocked when "it is shown as waiting in the pg_locks view".
- authentik's
  [refresh test](https://github.com/goauthentik/authentik/blob/version/2026.11.1/authentik/providers/oauth2/tests/test_token_refresh_concurrency.py)
  holds one request's transaction open until `pg_stat_activity` shows the other
  waiting for a lock.
- `testing/synctest` does not help: its
  [documentation](https://pkg.go.dev/testing/synctest) says a goroutine
  blocked on network I/O is not durably blocked.

pulsar does what authentik does: the test takes the lock, starts the request,
waits until PostgreSQL reports a waiter, then commits. The helper is
`postgrestest.WaitBlocked`. Tests that start several goroutines and check the
outcome can pass without the race having happened. Where two requests race
across separate transactions and neither blocks, no waiting is needed: the
test runs the steps in the order it wants.

Since #129 each race in the first table has a deterministic test; its pull
request lists them. The condition or lock behind each test it added was
removed, and the test failed.

## Which PostgreSQL versions

PostgreSQL [supports](https://www.postgresql.org/support/versioning/) a major
version for five years: 15 to 19 on 2026-12-23, and 18 until 2030-11-14. pgx
v5.13.0 [supports](https://github.com/jackc/pgx/blob/v5.13.0/README.md) the
majors of the last five years and names 14 to 18 for its tests. What Keycloak,
Hydra, Zitadel, Dex and Authelia support was not established.

#121 chose one major, 18, in CI and the Compose stacks; `docs/operations.md`
says so. It did not choose 19, which had had only its first release and which pgx
v5.13.0 did not name for its tests. pgx v5.14.0 added 19, so only the first reason
still holds. The survey had
recommended every major PostgreSQL supports, testing the oldest and the newest,
or one major if two CI runs were not worth it. From reading its SQL at the
survey, nothing in it needed a version newer than 10, where identity columns
arrived; it has not been run on 15, 16 or 19, so that they work is
**UNVERIFIED**.

## Rejected

- **Serializable or Repeatable Read**, as Dex uses for refresh tokens: a retry
  loop, and it settles nothing more.
- **A separate table for pending authorization requests**, claimed as Authelia
  does: the alternative had keeping scs proved awkward.

## What would change this

- A transaction whose rule spans rows with no common row to lock.
- One deletion on the order of a million rows: batches or autovacuum settings.
- Anything but pulsar's generated queries writing to these tables: `CHECK`
  constraints.
- A feature that needs a newer major, such as `ON CONFLICT DO SELECT`.
