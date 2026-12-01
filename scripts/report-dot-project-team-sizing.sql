\set ON_ERROR_STOP on

\echo 'maintainer-d .project team sizing report (read-only)'
\echo 'Use the largest managed roster below to set LFX_MAX_LOOKUPS for refill runs,'
\echo 'so a single project''s managed teams are never cut off by the per-run lookup cap.'

-- Reads the cached maintainers.yaml bodies only; changes no data.

\echo ''
\echo '1. How far the managed flag has spread into cached files'
SELECT
  count(*) AS with_file,
  count(*) FILTER (WHERE body ~ 'managed\s*:') AS declares_managed,
  count(*) FILTER (WHERE body ~ '(^|\n)\s*managed\s*:') AS declares_managed_uncommented,
  count(*) FILTER (WHERE body ~ '-\s+name:\s*["'']?project-maintainers') AS has_project_maintainers
FROM (
  SELECT maintainers_file_body AS body
  FROM dot_project_sync_states
  WHERE maintainers_file_body IS NOT NULL
) t;

\echo ''
\echo '2. Widest files by member-looking lines (all teams)'
SELECT
  s.project_id,
  (SELECT count(*) FROM regexp_matches(s.maintainers_file_body, '^\s+-\s+\S+\s*$', 'gm')) AS member_lines
FROM dot_project_sync_states s
WHERE s.maintainers_file_body IS NOT NULL
ORDER BY 2 DESC
LIMIT 10;

\echo ''
\echo '3. Largest managed rosters (distinct members of teams without managed: false)'
WITH lines AS (
  SELECT
    s.project_id,
    l.n,
    l.line
  FROM dot_project_sync_states s
  CROSS JOIN LATERAL regexp_split_to_table(s.maintainers_file_body, E'\n') WITH ORDINALITY AS l(line, n)
  WHERE s.maintainers_file_body IS NOT NULL
),
blocks AS (
  SELECT
    project_id,
    n,
    line,
    count(*) FILTER (WHERE line ~ '^\s*-\s*name:') OVER (PARTITION BY project_id ORDER BY n) AS block
  FROM lines
),
unmanaged AS (
  SELECT project_id, block
  FROM blocks
  WHERE block > 0
  GROUP BY project_id, block
  HAVING bool_or(line ~* '^\s*-?\s*managed:\s*["'']?false["'']?\s*(#.*)?$')
),
members AS (
  SELECT
    b.project_id,
    lower(trim(BOTH '@"''' FROM substring(b.line FROM '^\s+-\s+(\S+)\s*(#.*)?$'))) AS handle
  FROM blocks b
  WHERE b.block > 0
    AND b.line ~ '^\s+-\s+\S+\s*(#.*)?$'
    AND b.line !~ '^\s*-\s*name:'
    AND b.line !~ ':\s*(#.*)?$'
    AND NOT EXISTS (
      SELECT 1 FROM unmanaged u WHERE u.project_id = b.project_id AND u.block = b.block
    )
)
SELECT
  m.project_id,
  p.name AS project_name,
  count(DISTINCT m.handle) AS managed_members
FROM members m
JOIN projects p ON p.id = m.project_id
GROUP BY m.project_id, p.name
ORDER BY managed_members DESC
LIMIT 10;
