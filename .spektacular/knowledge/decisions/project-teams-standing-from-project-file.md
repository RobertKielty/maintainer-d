---
tags: [project-teams, migration, standing]
---

# A maintainer's standing comes from .project team membership, and the migration does not carry legacy standing across

Decision recorded 2026-12-02, for the #195 release: absence from a project's `.project` maintainers file means the person is no longer a maintainer of that project. Cleaning up the resulting gaps is left to a future release. Emeritus standing is not carried across either, because it is not a client-requested feature.

What the migration does with legacy data, measured on a rehearsal of the 2026-12-01 production dump:

- On projects with a parseable `.project` file (222 of 278), the file's teams replace all legacy links. 859 legacy links (633 Active, 226 Archived) were not carried into any team.
- On the other projects, Active links become a managed `maintainer-d` team and Archived links are dropped (148). The legacy links carry no `Emeritus` status, so the unmanaged `maintainer-d emeritus` team is never created.
- 434 maintainers had an Active legacy link and ended with no team: 309 genuinely unlisted, 119 duplicate rows and 6 `github_missing` rows. They drop out of FOSSA invitation lists, since only managed-team members qualify.
- Of the 33 maintainers whose old maintainer-level status was Emeritus, 14 sit in a managed team and 19 in none.

If a maintainer reports missing standing after the release, check whether their handle is in that project's `.project` file before looking for a migration bug.
