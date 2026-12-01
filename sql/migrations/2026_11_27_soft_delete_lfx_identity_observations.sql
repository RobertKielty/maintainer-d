-- Soft-deletes every live `lfx` maintainer identity observation, so the
-- project-teams rebuild (cncf/maintainer-d#172, folding in #171) can
-- regenerate LFX results against the new team-based association. Rows are
-- never removed: they keep their data and get deleted_at set to this run's
-- timestamp, which is printed below so the run can be undone exactly.
--
-- Run once, after a fresh backup, after the schema migration:
--   make lfx-observation-soft-delete-job
--   (or: psql "$MD_DB_DSN" -f sql/migrations/2026_11_27_soft_delete_lfx_identity_observations.sql)
-- A second run changes nothing: only rows with deleted_at IS NULL are touched.
--
-- To restore exactly this run's rows, use the printed run_at value:
--   UPDATE maintainer_identity_observations
--      SET deleted_at = NULL
--    WHERE source = 'lfx' AND deleted_at = '<run_at>';
\set ON_ERROR_STOP on

SELECT now() AS run_at \gset
\echo 'lfx identity observation soft-delete run_at =' :'run_at'

BEGIN;

SELECT count(*) AS live_lfx_observations_before
FROM maintainer_identity_observations
WHERE source = 'lfx' AND deleted_at IS NULL;

UPDATE maintainer_identity_observations
   SET deleted_at = :'run_at'
 WHERE source = 'lfx'
   AND deleted_at IS NULL;

SELECT count(*) AS soft_deleted_this_run
FROM maintainer_identity_observations
WHERE source = 'lfx' AND deleted_at = :'run_at';

COMMIT;

\echo 'Record the run_at value above; it is the key for restoring these rows.'
