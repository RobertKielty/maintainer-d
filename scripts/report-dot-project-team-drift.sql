\set ON_ERROR_STOP on

\echo 'maintainer-d .project team drift report (read-only)'
\echo 'Lists teams whose name suggests former maintainers or reviewers'
\echo '(emeritus, alumni, reviewer, past, former) but that do not say managed: false.'
\echo 'Under .project''s rule (cncf/automation#602) a team without managed: false is managed,'
\echo 'so its members are provisioned and counted as active maintainers. Each row is a fix'
\echo 'to raise as a PR against that project''s .project repo.'

-- Reads the cached maintainers.yaml bodies only; changes no data.
--
-- Team blocks are found line by line: a team starts at a `- name: <team>`
-- line and runs until the next team's `- name:` line. A block is unmanaged
-- when it contains a `managed: false` line. This is a regex approximation of
-- the Go parser (dotproject.ParseMaintainerTeams); treat it as a worklist,
-- not as the source of truth.
WITH lines AS (
  SELECT
    s.project_id,
    l.n,
    l.line
  FROM dot_project_sync_states s
  CROSS JOIN LATERAL regexp_split_to_table(s.maintainers_file_body, E'\n') WITH ORDINALITY AS l(line, n)
  WHERE s.maintainers_file_body IS NOT NULL
),
marked AS (
  SELECT
    project_id,
    n,
    line,
    nullif(btrim(substring(line FROM '^\s*-\s*name:\s*([^#]*)'), E' \t"'''), '') AS team_name
  FROM lines
),
blocks AS (
  SELECT
    project_id,
    n,
    line,
    team_name,
    count(team_name) OVER (PARTITION BY project_id ORDER BY n) AS block
  FROM marked
),
teams AS (
  SELECT
    project_id,
    block,
    max(team_name) AS team_name,
    bool_or(line ~* '^\s*-?\s*managed:\s*["'']?false["'']?\s*(#.*)?$') AS managed_false,
    bool_or(line ~* '^\s*-?\s*managed:') AS has_managed_line
  FROM blocks
  WHERE block > 0
  GROUP BY project_id, block
)
SELECT
  p.id AS project_id,
  p.name AS project_name,
  t.team_name,
  t.has_managed_line AS declares_managed
FROM teams t
JOIN projects p ON p.id = t.project_id
WHERE t.team_name ~* '(emeritus|alumni|reviewer|past|former)'
  AND NOT t.managed_false
  AND p.deleted_at IS NULL
ORDER BY p.name, t.team_name;
