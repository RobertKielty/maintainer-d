Single registered repo: `maintainer-d` (Go BFF + Next.js web). The change is almost entirely in the web app, with one small backend addition.

### Alternatives considered and rejected
- **Filter the "no email" list by parsing the ineligible `reason` string** (`web/src/components/ProjectReconciliationCard.tsx` renders `maintainer.reason`; `classifyIneligibleMaintainers` in `cmd/web-bff/main.go` joins reasons with ", " e.g. "Not on a managed team, Missing email"). Rejected: string matching on display text is brittle and would silently break if a reason is reworded. Chosen instead: add two booleans to the ineligible summary (`missingEmail`, `onManagedTeam`).
- **Resolve invite → GitHub handle/name in the BFF** (`handleFossaInvites`, `cmd/web-bff/main.go` ~6246, builds `fossaInviteSummary` with `MaintainerID` but no handle). Rejected: the page already holds every maintainer on the project in `maintainers`, `fossaTeamMembers`, `fossaInviteIneligible`, `fossaInviteCandidates` and already builds id→teams lookup maps the same way (`projectTeamsByMaintainerId`, ProjectReconciliationCard.tsx ~745-770). A frontend lookup needs no API change.
- **Reuse `GitHubHandle` (components/GitHubHandle.tsx) as is.** Rejected: it shows only `@handle` with a name tooltip, no photo, and its styles live in ProjectReconciliationCard.module.css, tied to that card. Extend/replace with a shared card instead.
- **Plain `<img>` for the photo.** Rejected: `MaintainerCard.tsx` (~343-350, ~478) uses `next/image` with `https://github.com/<handle>.png?size=…`; `next.config.mjs` already allows hosts `github.com` and `avatars.githubusercontent.com`. Follow that pattern, with an initials fallback on error (MaintainerCard `avatarColor`, ~81, and `erroredAvatarHandle` state, ~334).
- **Copy via a new helper library.** Rejected: `navigator.clipboard.writeText` with a short "copied" state is already the pattern (`src/app/companies/[id]/page.tsx` ~223-232).

### Chosen approach — evidence
- Pending table: `ProjectReconciliationCard.tsx` ~1680-1770 (`<h4>PENDING INVITATIONS</h4>`, columns Maintainer Email / FOSSA TEAM / PROJECT TEAM / Status / …, rows from `pendingInvites`, ~601-611: status `pending`, or `accepted` with team assignment not `done`). Each invite carries optional `maintainerId`; `inviteProjectTeams` (~773) already resolves a maintainer by id then by email, so the same id→person lookup gives handle and name.
- Ineligible table: ~1797-1835, titled `NOT ELIGIBLE FOR INVITES` (the user calls it "Maintainers ineligible for invitation"), columns Maintainer Name / GitHub / PROJECT TEAM / CNCF Registered Email / Reason; GitHub cell is currently plain text.
- Backend summary: `fossaInviteIneligibleSummary` (`cmd/web-bff/main.go:722`) has ID, Name, GitHub, Email, Reason, Teams. `classifyIneligibleMaintainers` (~6722) already computes both conditions separately before joining them. Existing test: `cmd/web-bff/fossa_invite_candidates_test.go:95`.
- Decision entry `decisions/project-teams-standing-from-project-file.md`: only managed-team members qualify for FOSSA invitation lists, and standing derives from `.project` team membership. This matches the spec's "managed team + no email" rule; no conflict.
- Tests: BDD scenarios live in `features/web/license_checker.feature` (Scenario "Display pending invitations in the UI" ~84; "A maintainer only on unmanaged teams is not eligible…" ~183) with steps in `web/tests/steps/license_checker.steps.js` (~201-232, heading-table check `the PENDING INVITATIONS table is shown with headings`). Go tests use Postgres containers (`setupPostgresTestDB`). Web unit tests use `node:test` (`ProjectAddMaintainerModal.test.ts`); there is no `test` script in package.json, only `test:bdd`, `lint`, `typecheck`.
- FOSSA poller: `cmd/fossa-poller/main.go:35` default `-interval=5m`, manifest passes `-interval=5m`; it adds accepted invitees to their team, so accepted-but-unassigned rows are short-lived.

### Files examined
- maintainer-d:web/src/components/ProjectReconciliationCard.tsx:601 — pendingInvites filter
- maintainer-d:web/src/components/ProjectReconciliationCard.tsx:745-790 — id/email lookup maps and inviteProjectTeams
- maintainer-d:web/src/components/ProjectReconciliationCard.tsx:1680-1770 — pending invitations table
- maintainer-d:web/src/components/ProjectReconciliationCard.tsx:1797-1835 — NOT ELIGIBLE FOR INVITES table
- maintainer-d:web/src/components/GitHubHandle.tsx:1 — handle link + name tooltip, no photo, one caller (DotProjectMaintainerFileViewer.tsx:710)
- maintainer-d:web/src/components/MaintainerCard.tsx:81,334-350,478-490 — avatar photo + initials fallback
- maintainer-d:web/src/components/ProjectReconciliationCard.module.css:813-857 — .githubHandle styles (hard-coded pink, tooltip uses theme vars)
- maintainer-d:web/src/app/companies/[id]/page.tsx:223 — clipboard copy pattern
- maintainer-d:web/next.config.mjs:13 — allowed remote image hosts
- maintainer-d:cmd/web-bff/main.go:722,6246,6722 — ineligible summary, invites response, classifier
- maintainer-d:features/web/license_checker.feature:84,183 and web/tests/steps/license_checker.steps.js:201-232 — BDD coverage to extend
- maintainer-d:cmd/fossa-poller/main.go:35 — poll interval

### External references
- None needed. GitHub serves `https://github.com/<handle>.png` as the public avatar (already used in the app).

### Prior plans / specs consulted
- Spec 20261207144952-73e416a4-fossa-pending-invites-github-ids (this plan). No prior plans touch this area; the earlier project-scoped-lfx-sync spec is context only (it copies LFX emails onto records, which is what moves people off the no-email list).

### Open assumptions
- An invite whose `maintainerId` is missing or not in any of the project's loaded maintainer lists has no resolvable handle; it shows a dash in the new column and is left out of the copy. (User said the table is project-scoped, so this should be rare.)
- Both new tables stay visible only when FOSSA is selected, as today; the ineligible table renders only when it has rows, so its button needs no separate empty state beyond the disabled state for a list with no email-less people.
- Photos load from GitHub in the browser; offline/blocked image → initials fallback.

### Rehydration cues
- `spektacular spec file read 20261207144952-73e416a4-fossa-pending-invites-github-ids`
- Re-read `ProjectReconciliationCard.tsx` lines ~590-790 and ~1680-1835, `GitHubHandle.tsx`, `MaintainerCard.tsx` avatar code, `classifyIneligibleMaintainers` and its test.
- Theme rule: `AGENTS.md` "Web UI Theme Rule" — use `globals.css` variables, check light and dark.
