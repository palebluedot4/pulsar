---
paths: ["**/*.sql"]
---

# SQL

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here. `make check` covers `NOT IN` with a query,
`LIMIT` without `ORDER BY` in a `:many` query and writes without `WHERE`; once `make db` has run, also column types and
unindexed foreign keys.

## Authorities

Where they disagree, the higher one wins.

1. The PostgreSQL 18 manual.
2. "Don't Do This" on the PostgreSQL wiki.
3. The sqlc docs, for annotations and generated code.
4. Squawk's rule pages, for changing a table in use.
5. The examples in the PostgreSQL manual, then the surrounding file.

Not authorities: sqlstyle.guide, and the guides of GitLab, dbt, Mozilla and Kickstarter.

## Queries

- **SQL-1** Lay out like the PostgreSQL manual, then the surrounding file: keywords in upper case, names in lower
  case, no aligned "river". No formatter does it.
- **SQL-2** Write many rows in one statement (`INSERT … SELECT unnest(@ids::bigint[])`, or `:copyfrom`), not in a
  loop: each turn is a round trip.
- **SQL-3** To use what a `WITH … UPDATE` changed, read its `RETURNING`: the other parts of the statement still see
  the old rows.
- **SQL-4** `now()` is when the transaction began. To measure or expire inside a long one, use `clock_timestamp()`.
- **SQL-5** Insert-if-absent is `ON CONFLICT`, never a `SELECT` first: two requests can both find nothing.
  `DO NOTHING RETURNING` returns no row on a conflict, so handle that case.
- **SQL-6** With `LIMIT`, end `ORDER BY` with a unique column, or pages repeat and skip rows.

## Migrations

- **SQL-7** Constraints and indexes have the names PostgreSQL would give them, written out or not:
  `orders_user_id_fkey`, `orders_user_id_idx`. No `fk_` or `idx_` prefix: errors and tools show the default form.
- **SQL-8** Never edit a migration that a deployed database has run: it will not run again there.
- **SQL-9** On a table in use, start with `SET LOCAL lock_timeout = '2s'`: a waiting `ALTER` blocks every query
  behind it. Add constraints `NOT VALID` and validate in the next migration. Build indexes `CONCURRENTLY`, in a file
  of their own with `-- +goose NO TRANSACTION` and plain `SET`.
- **SQL-10** Drop or rename a column only in a release after the last one that reads it: both run during a deploy.

## Comments and messages

- **SQL-11** A comment next to `-- name:` becomes the Go doc comment, and so does a header at the top of the file: put
  notes about the whole file elsewhere. The reason for `@sqlc-vet-disable` goes on its own line above, since every
  word after it is read as a rule name.
- **SQL-12** `RAISE`: the message starts in lower case and has no period; `DETAIL` and `HINT` are full sentences.
  `COMMENT ON` has no period, and only for a schema that people read without the repository.
