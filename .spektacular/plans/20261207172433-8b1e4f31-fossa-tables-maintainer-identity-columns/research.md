---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Research: 20261207172433-8b1e4f31-fossa-tables-maintainer-identity-columns

## Alternatives considered and rejected

- **Add a back-end `reason`/`lastSyncAt`-per-person field.** Rejected: user's hard constraint is front-end only; every needed fact is already on the page (see evidence).
- **Count the hourly dot-project-sync job in the last-sync time.** Rejected: it does not copy emails and records no per-project time (spec Non-Goals).
- **A second card component next to GitHubIdentityCard.** Rejected: spec says rename the existing one (web/src/components/GitHubIdentityCard.tsx) and reuse it everywhere.
- **New sync path for the re-check button.** Rejected: reuse `onRunLfxSync` (ProjectRouteClient.tsx ~572), which already handles 409/503, polling and refresh.
- **Parse the back-end `reason` string for wording.** Rejected: `reason` is a joined string ("Not on a managed team, Missing email"); the front end derives its own wording from `onManagedTeam`, `missingEmail`, `github` (already sent, added in previous spec).

## Chosen approach — evidence
- Per-team managed flag: `ProjectTeamSummary {name, managed}` is passed as `teams` prop (ProjectReconciliationCard.tsx:30-35, :190; ProjectRouteClient.tsx:551). Person `teams` are names; look up managed flag by name from `teams` (pattern already at :691-700).
- Ineligible reasons: cmd/web-bff/main.go:6731-6768 sends `missingEmail`, `onManagedTeam`, `github`; precedence (not managed / missing email / missing handle) can be re-derived in the client. Not-managed wins the label; managed + no email -> no-email reason; managed + email + no handle -> "Missing GitHub handle".
- Last sync: `lfxLastSyncAt`, `lfxLastSyncStatus` props (:197-198) shown in header at ~:1989; derived from PROJECT_LFX_SYNC_* audit rows (project's own, excludes hourly job).
- Re-check: `onRunLfxSync` (:199, ~:2008), staff-only via `canEdit` (ProjectRouteClient.tsx:565 `role === "staff"`); server returns 409 if running; handler polls then `handleRefresh()` so lastSyncAt and lists update (projectDataHasChanged compares lfxLastSyncAt, ProjectRouteClient.tsx:185). The existing header button state `lfxSyncRunning` (card state) should be shared so the row button disables while a sync runs.
- Re-send time: poller `fossaInviteTTL = 48h` (cmd/fossa-poller/main.go); table uses 72h at ProjectReconciliationCard.tsx:~1798 (bug to fix).
- Status/accepted rows: `pendingInvites` filter (:606) and `inviteStatusLabel` (:595) already keep accepted-not-on-team rows; keep.
- Unmatched FOSSA members: `member.id` 0 -> card with no links + "not in maintainer-d" note.
- Tables to change: CNCF FOSSA TEAM (:1461), eligible table (~:1573-1690), PENDING INVITATIONS (~:1723-1830), NOT ELIGIBLE (~:1862-1910). REPOS IMPORTED untouched.

## Files examined
- maintainer-d:web/src/components/ProjectReconciliationCard.tsx:20-90 — summary types (teams are string[]; ineligible has missingEmail/onManagedTeam optional)
- maintainer-d:web/src/components/ProjectReconciliationCard.tsx:595-640,745-830 — statuses, pendingInvites, team lookups, invitePerson
- maintainer-d:web/src/components/ProjectReconciliationCard.tsx:1455-1570 — FOSSA team table (Maintainer Name, GitHub, PROJECT TEAM, FOSSA Email, Role, Maintainerd Match)
- maintainer-d:web/src/components/ProjectReconciliationCard.tsx:1725-1980 — invitations and not-eligible tables
- maintainer-d:web/src/components/ProjectReconciliationCard.tsx:1985-2030 — LFX last-sync text and LFX SYNC button
- maintainer-d:web/src/app/projects/[id]/ProjectRouteClient.tsx:105-135,185-240,525-620 — prop wiring, change detection, onRunLfxSync
- maintainer-d:cmd/web-bff/main.go:6731-6768 — classifyIneligibleMaintainers
- maintainer-d:web/src/components/GitHubIdentityCard.tsx, CopyHandlesButton.tsx, web/src/utils/githubHandles.ts — to rename/keep
- maintainer-d:features/web/license_checker.feature, web/tests/steps/license_checker.steps.js — BDD headings steps to update

## External references
- None.

## Prior plans / specs consulted
- 20261207144952-73e416a4-fossa-pending-invites-github-ids (built this session): card, copy buttons, BDD helpers to reuse; lesson: extensionless-import unit tests need scratch copy with .ts; card must render for every row.
- 20261207124832-23631190-project-scoped-lfx-sync: defines lfxLastSyncAt provenance and the one-at-a-time sync rule.

## Open assumptions
- User decision (2026-12-07): every maintainer is on at least one named team, managed by default or explicitly `managed: false` in the project's maintainers YAML, so a person's `teams` is never empty and every team name resolves in the project `teams` list. A name that still fails to resolve is treated as un-managed as a defensive fallback only, with no special UI. Team lists show every team, with `(managed: false)` after a team the YAML explicitly marks not managed and nothing after managed teams (user decision, replacing earlier dash and `managed:false` text ideas); a person on no team at all shows nothing special. Such no-team maintainers (434 from the legacy migration) are destined to be removed for projects that adopted .project; only a few un-adopted projects (e.g. Kubernetes, Istio) remain as legacy exceptions. If the BDD seed shows otherwise, STOP and ask. Deferred by the user: strict monitoring of the cncf/automation repo that defines the maintainers.yaml syntax, and using its syntax checker here (REMIND the user).
- The `teams` prop reaches every table's component scope (it does: used at :430, :691).
- Sort buttons on the FOSSA team table (name/email/role) survive: sort header lives in the MAINTAINER/FOSSA EMAIL/FOSSA ROLE headings.
- 10-minute threshold is evaluated with client time against `lfxLastSyncAt`; minor clock skew accepted.
- No back-end change is required; if any proves necessary, STOP and pitch to the user.

## Drafting assumptions

### Front-end-only data sufficiency (discovery)
- **Decision**: Plan with no back-end change; derive reason wording and managed flags in the client.
- **Rationale**: All needed fields are already on the page; user's hard constraint.
- **Rejected**: New API fields (needs user approval and none is needed).

### Chosen direction: client-side helpers + re-column in place (architecture)
- **Decision**: Pure helpers in web/src/utils (unit-tested) plus in-place re-columning of the four tables; share `lfxSyncRunning` between header and row button.
- **Rationale**: Front-end only; reuses existing sync action; testable logic.
- **Rejected**: back-end reason/sync-time fields (violates constraint); extracting each table into its own component now (larger refactor than asked).

### Conventions selected (architecture)
- **Decision**: Kept theme rule, minimal-changes, commit style, BDD/test-web DSN rule; dropped FOSSA/Postgres rules except as "not engaged".
- **Rationale**: Only those bear on a front-end re-column.
- **Rejected**: listing the whole knowledge base (the repo knowledge store has no always-applied entries).

### Not-eligible table drops the separate email column (tasks)
- **Decision**: Columns are exactly MAINTAINER, PROJECT TEAM, REASON FOR INELIGIBILITY, as the spec and user list; the old CNCF Registered Email column is removed there.
- **Rationale**: The spec states these three columns; the reason carries the email fact.
- **Rejected**: keeping the email column (not in the user's list).

### Re-send column title (tasks)
- **Decision**: Title "RE-SENT IF NOT ACCEPTED BY" (user said keep expiry, relabel).
- **Rejected**: leaving "Estimated time of expiry" (misleading: the poller re-sends).


## Rehydration cues
- `spektacular spec file read 20261207172433-8b1e4f31-fossa-tables-maintainer-identity-columns`
- Re-read ProjectReconciliationCard.tsx sections above and GitHubIdentityCard.tsx.
- Seed data: cmd/web-bff-seed/main.go (Fossa Full/Partial/Invites/Missing Email).
