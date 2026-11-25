---
name: database
description: Database conventions for this project - Postgres through pgx, one database and login per app (on the app's server, or on Neon), sqlc queries and their generated Go, dynamic filters and allow-listed sorting, transactions, goose migrations that run at start-up and must be additive, and the db-init, migrate and new-migration commands. Use when changing the schema, writing or calling queries, or touching database connections.
---

# Database

- **Postgres through pgx v5** (`pgxpool`), opened once in `serve()` (`cmd/app/serve.go`) and passed down (`db.Open`, `internal/db/open.go`).
- **One database and one login per app.** On the app's own server, `mise run db:init` (`app db-init`) creates both from `DATABASE_URL`, using `DATABASE_ADMIN_URL`, a login that may create roles and databases. It is idempotent; running it again resets the login's password to the one in `DATABASE_URL`. The server never uses the admin URL, and production never sets it.
- **Neon instead:** create the database with Neon (a branch for development, one for production). Set `DATABASE_URL` to the pooled URL and `DATABASE_MIGRATE_URL` to the direct one; skip `db:init`.
- **Queries are written in SQL** in `internal/db/queries/<entity>.sql`. sqlc reads the schema from the migrations and generates typed Go into `internal/db` (`models.go`, `queries.go`, `<entity>.sql.go`). Never edit those files; run `mise run gen`.
- **Migrations are goose SQL files** in `internal/db/migrations`, embedded in the binary and applied by the app at every start, under a Postgres advisory lock.

## Writing queries

```sql
-- name: GetInvoice :one
SELECT * FROM invoices WHERE id = @id AND owner_id = @owner_id;

-- name: ListOpenInvoices :many
SELECT id, number, customer, total_cents, due_on FROM invoices WHERE owner_id = @owner_id AND paid_at IS NULL ORDER BY due_on;

-- name: MarkPaid :execrows
UPDATE invoices SET paid_at = now() WHERE id = @id AND owner_id = @owner_id;
```

- The comment names the method and its kind: `:one` (returns `db.ErrNoRows` when nothing matches), `:many` (an empty slice, never nil), `:exec`, `:execrows` (rows affected, for "did it exist?").
- Name parameters with `@name`. A query with more than one parameter takes a generated `XParams` struct (`query_parameter_limit: 1` in `sqlc.yaml`), so call sites read as named fields.
- Put the owner in every query on user data (`AND owner_id = @owner_id`), so an id from the URL never reaches someone else's row.
- Select the columns a page needs. `SELECT *` is fine for whole rows (`db.User`).
- **Nullable columns** become pointers (`*string`, `*time.Time`); `timestamptz` and `date` are `time.Time`. Type overrides are in `sqlc.yaml`.
- **Do not leave apostrophes or double quotes in comments inside a query.** sqlc 1.31's rewriter misparses them. Use `sqlc.arg(name)` instead of `@name` where `@name::type` sits inside parentheses or arithmetic.
- Expressions sqlc cannot type come back as `interface{}`. Cast them with a name: `count(*)::int AS total`, `sum(x)::bigint AS total`.

### Optional filters and sorting

sqlc has no dynamic SQL. Optional filters use a nullable parameter; sorting uses `CASE` over a fixed set of keys that the handler allow-lists with `web.ParseTableQuery`:

```sql
-- name: ListNotes :many
SELECT id, title, created_at FROM notes
WHERE user_id = @user_id
  AND (sqlc.narg(search)::text IS NULL OR title ILIKE '%' || sqlc.narg(search)::text || '%')
ORDER BY
  CASE WHEN @sort::text = 'title' AND NOT @descending::bool THEN lower(title) END ASC,
  CASE WHEN @sort::text = 'title' AND @descending::bool THEN lower(title) END DESC,
  CASE WHEN @sort::text = 'created' AND NOT @descending::bool THEN created_at END ASC,
  CASE WHEN @sort::text = 'created' AND @descending::bool THEN created_at END DESC,
  id DESC
LIMIT @page_size OFFSET @page_offset;
```

Pair a list with a `Count…` query using the same filters for the pager. Never build SQL from strings. If a screen truly needs free-form queries (user-chosen columns or many optional filters), discuss a small query builder with the user first rather than concatenating SQL.

## Transactions

`db.InTx(ctx, pool, func(q *db.Queries) error { … })` runs the function in one transaction: it commits when the function returns nil and rolls back otherwise. Every query inside uses the `q` it receives. Keep network calls and slow work out of a transaction.

## Migrations

```sh
mise run db:new add_invoices      # internal/db/migrations/<UTC timestamp>_add_invoices.sql
```

```sql
-- +goose Up
CREATE TABLE invoices (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id   text NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    number     text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX invoices_owner_id_idx ON invoices (owner_id);

-- +goose Down
DROP TABLE invoices;
```

- **Additive only.** A new release migrates at start, while the previous binary may still be running (and a rollback runs the previous binary on the new schema). So add tables, nullable columns or columns with defaults, and indexes. A rename or drop takes two releases: stop using the old thing first, remove it in the next.
- **Never edit a migration that has been released.** Write a new one.
- **Timestamps, not sequence numbers,** so branches never collide; the provider allows a migration from a merged branch to land older than the latest applied one.
- Add the indexes your queries filter and sort on. Large indexes on big tables: `CREATE INDEX CONCURRENTLY` in a migration of its own, with `-- +goose NO TRANSACTION`.
- Reference data is inserted by a migration (`INSERT … ON CONFLICT DO NOTHING`). There is no separate seed script; the super admin is synced at start-up (`auth`).
- After a migration, run `mise run gen`: sqlc reads the new schema, and changed columns show up as compile errors where queries use them.

## Connections and operations

- `DATABASE_URL` for local development: `postgres://<app>:<password>@localhost:5432/<app>?sslmode=disable`. In production on the same server, use `localhost` too; for Neon, `sslmode=require`.
- The pool's defaults suit a small app (connections recycle after 30 minutes). Pass `pool_max_conns=N` in the URL to change the size.
- Backups: on the app's server, a nightly `pg_dump -Fc` of the app's database to storage off the machine (the `deploy-vm` skill has the timer). Neon keeps its own history.
- `psql "$DATABASE_URL"` reaches the development database; never point local tools at production.
