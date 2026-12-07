---
tags: [migration, project-teams, logging]
---

# The project-teams backfill log reports counts from before merging, not what was stored

The `project-teams backfill:` line from `cmd/migrate` counts parsed teams and matched members as it goes. `replaceDotProjectTeams` then merges same-named teams within a project and de-duplicates members, so the stored rows are fewer than the logged numbers. In a rehearsal on the 2026-12-01 production dump the log said 485 dot-project teams and 4,481 memberships; the tables held 450 and 4,421. Nothing was lost: the difference was 4 projects with same-named teams and members listed twice.

Two more reasons the numbers do not add up the way they look:

- Links on adopted projects (those with a parseable `.project` file) are replaced by the file's teams, not carried over. Only the unadopted projects' links reach the `retired/archived links dropped` and legacy-membership counts. In the rehearsal, 4,662 legacy links split into 4,122 on adopted projects and 540 on unadopted ones, and the 540 equalled 392 legacy memberships plus 148 dropped.
- A dot-project team whose listed handles match no maintainer row is stored empty. The rehearsal had 3.

Verify a run against the tables, not the log: count `project_teams` by `source` and `project_team_maintainers`.
