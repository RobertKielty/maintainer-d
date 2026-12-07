---
tags: [postgres, restore, local-dev]
---

# Restoring a production dump needs a pg_catalog.unaccent shim, not just the extension

The generated search columns on `projects` and `maintainers` call `unaccent_immutable`, and that function calls `unaccent()` without a schema (`cmd/migrate/main.go`, the `unaccent_immutable` definition). `pg_restore` runs with an empty `search_path`, so the call cannot resolve and those two tables are never created, even when the `unaccent` extension is installed. About 26 follow-on errors cascade (`relation "public.projects" does not exist`, `relation "public.maintainers" does not exist`), and a later `go run ./cmd/migrate` fails on a foreign key to the missing `projects` table, which looks like a migration bug but is not.

Tested on the 2026-12-01 production dump: extension plus `PGOPTIONS='-c search_path=public'` still fails with those errors. Extension plus the shim restores cleanly (278 projects), and no `PGOPTIONS` is needed.

Before restoring into any database that lacks it, create both (this is what `scripts/pg_restore_init.sh` does):

1. `CREATE EXTENSION IF NOT EXISTS unaccent; CREATE EXTENSION IF NOT EXISTS pg_trgm;`
2. `CREATE OR REPLACE FUNCTION pg_catalog.unaccent(text) RETURNS text LANGUAGE sql IMMUTABLE AS $$SELECT public.unaccent($1);$$;`

This applies to every restore into a fresh database, including a production rollback, not only local rehearsals. After a schema reset with `cmd/testdb-reset`, recreate both before restoring. `--clean` only drops objects that are in the dump, so rows in tables the dump lacks (such as `project_teams`) survive a restore into a seeded database and contaminate a migration rehearsal; reset first.

A single `unrecognized configuration parameter "transaction_timeout"` error is harmless: the `pg_restore` client is newer than the Postgres 16 server. It makes the command exit 1 even though the restore succeeded.

After the restore, `/auth/test-login?login=staff-tester` returns 403, because the dump replaces the seeded `staff_members` with production's. `scripts/refresh-local-podman-db.sh` re-inserts the user; do the same by hand: a `staff_members` row with `name='Staff Tester'`, `git_hub_account='staff-tester'` and the `staff@example.com` emails, inserted only if it does not exist.
