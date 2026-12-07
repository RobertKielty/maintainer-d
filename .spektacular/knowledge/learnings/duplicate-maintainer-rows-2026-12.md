---
tags: [data-quality, maintainers, duplicates]
---

# Production has duplicate maintainer rows because nothing enforces one row per GitHub handle

Snapshot from the 2026-12-01 production dump (3,277 live maintainers):

- 141 handles have more than one row (136 pairs, 5 triples), 146 extra rows. Only 8 groups differ by case or a leading `@`; the rest are exact repeats. Extra rows were created on two days: 82 on 2026-07-08 and 59 on 2026-01-08.
- `maintainers` has no unique index on the handle, only a trigram search index, so an importer that appends will create duplicates. The merge script (`scripts/merge-safe-duplicate-maintainers.sh`) landed on 2026-06-24, before the July batch, so either it was never applied to production or the importer keeps re-creating them. This is unresolved.
- In 135 of the 141 groups the emails differ, typically a real address against the `EMAIL_MISSING` sentinel. One group differs in name. No group has conflicting `lfx_user_id` values.
- Of the extra rows, 142 have identity observations, 17 have `remote_team_users` rows and 12 have team memberships.
- In every group the lowest id is also the oldest row, so the migration's "lowest id wins" handle matching and the merge script's canonical choice agree.
- Other gaps: 17 rows use the placeholder handle `github_missing`, 671 have `EMAIL_MISSING`, 7 have an invalid email, 814 have no company, and only 271 have an `lfx_user_id`.

The existing merge script, run as a dry run on the migrated copy, would merge 114 groups (118 rows soft-deleted, 468 observations, 42 audit logs, 15 `remote_team_users` and 4 invitations moved) and leave 26 for human review: 23 with conflicting observation LFIDs, 2 with corrupt emails, 1 name mismatch. It works on project teams, so run it only after the project-teams migration.

Durable fixes are a unique index on the normalised handle once the merge is done, and an importer that upserts. Re-measure before relying on these numbers; they describe one day.
