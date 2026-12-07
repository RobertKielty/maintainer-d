---
tags: [dot-project, project-teams, parsing]
---

# A .project maintainers file lists teams per repo, and sync flattens them into one team per name

The `maintainers:` list in a project's `.project` file has one entry per repo, each with its own `project_id`, `org` and `teams`. HAMi's file has 20 entries (`HAMi`, `HAMi-core`, and so on), and every entry repeats the team names `project-maintainers` and `reviewers` with a small member list of its own.

`ParseMaintainerTeams` returns every entry's teams, and `replaceDotProjectTeams` (`db/store_impl.go`) then merges teams that share a name within a maintainer-d project: members are unioned, and the `managed` flag of the last entry wins. HAMi's 20 and 12 entries became one `project-maintainers` team (10 people) and one `reviewers` team (15), 17 distinct people in all. Which repo a person maintains is lost.

Consequences to keep in mind:

- The team roster cannot say who maintains a given repo, only who appears anywhere in the file.
- Two maintainer-d projects can carry the same file. Envoy (4) and Envoy: AI Gateway (5) both show one 43-person `maintainers` team, so the sub-project shows its parent's whole roster.
- Same-name entries with different `managed` values collapse to the last one, which could flip a person between managed and emeritus. In the 2026-12-01 data no merged group had conflicting values (every flag was unset, meaning managed).
- `reviewers` is managed unless the file says `managed: false`, so reviewers-only people count as eligible maintainers for FOSSA invitations and LFX lookups.

The `project_id` field and the per-repo layout come from the upstream tool (`cncf/automation`, `utilities/dot-project`), not from maintainer-d. The upstream code is due for review after the #195 release.
