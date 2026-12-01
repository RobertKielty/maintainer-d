#!/usr/bin/env sh
set -eu

DUMP_PATH="/docker-entrypoint-initdb.d/maintainerd.dump"

if [ ! -f "$DUMP_PATH" ]; then
  echo "pg_restore_init: no dump found at $DUMP_PATH, skipping"
  exit 0
fi

echo "pg_restore_init: restoring $DUMP_PATH into ${POSTGRES_DB}"
echo "pg_restore_init: ensuring required extensions (unaccent, pg_trgm)"
PGPASSWORD="${POSTGRES_PASSWORD}" psql -v ON_ERROR_STOP=1 -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" <<'SQL'
SELECT name, installed_version, default_version FROM pg_available_extensions WHERE name IN ('unaccent','pg_trgm');
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
-- Ensure unaccent resolves even if search_path does not include public during restore.
CREATE OR REPLACE FUNCTION pg_catalog.unaccent(text)
RETURNS text
LANGUAGE sql
IMMUTABLE
AS $$SELECT public.unaccent($1);$$;
SELECT unaccent('test');
SQL
PGPASSWORD="${POSTGRES_PASSWORD}" PGOPTIONS='-c search_path=public' \
  pg_restore --exit-on-error --verbose --no-owner --no-privileges -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" "$DUMP_PATH"
