---
tags: [migration, project-teams, scripts]
---

# The maintainer clean-up scripts only work after the project-teams migration

Since #195, `scripts/delete-maintainer-d-project.sql` and `scripts/merge-safe-duplicate-maintainers.sh` operate on `project_teams` and `project_team_maintainers`. Neither mentions `maintainer_projects`. Run before the migration they would leave legacy links behind or fail on foreign keys, so run them after it.

`OPS.MD` step 1 of "Rebuild maintainer data under project teams" still says to delete the test project before the migration. That text predates the script change and is stale.

Both default to a dry run: the delete script needs `-v apply=true`, and the merge script needs `--apply`. The delete script is a hard delete in one transaction and reports counts. On the 2026-12-01 data it covered 1 project, 1 team, 2 memberships, 1 `remote_teams` row and 2 `remote_team_users` rows.

Deleting the local `remote_teams` row does not delete the FOSSA team it records (`remote_team_id` is sourced from the FOSSA API). Check FOSSA for a leftover team by hand.

The `--env local` mode of the merge script goes through `scripts/psql-local-maintainerd.sh`, which reads `MD_DB_HOST`, `MD_DB_PORT`, `MD_DB_NAME`, `MD_DB_USER` and `MD_DB_PASSWORD` from the environment. Check or override all five before a dry run.
