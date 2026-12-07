# Working context: fossa-tables-maintainer-identity-columns

## Problem
Follow-up to the merged-locally spec 20261207144952-73e416a4-fossa-pending-invites-github-ids. The user liked it ("It's what I asked for") and wants the FOSSA tables on the project page made consistent, with a renamed, re-linked card, and an LFX-sync note on the no-email reason.

## User's requests (their words, lightly trimmed)
1. Rename GitHubIdentityCard to MaintainerIdentityCard. 1.1 the maintainer NAME is the href to the maintainer-d record. 1.2 the @GitHub ID is the href to their GitHub page (replaces the separate small GitHub icon).
2. Make the tables on the /fossa route consistent: ALWAYS use the MaintainerIdentityCard as the first column in ALL tables.
   - CNCF FOSSA TEAM: MAINTAINER (card) | CNCF PROJECT TEAM (the managed CNCF project team where they received the entitlement to be onboarded) | FOSSA EMAIL | FOSSA ROLE; remove "maintainerd Match".
   - PENDING INVITATIONS becomes "FOSSA INVITATIONS SENT AND PENDING": MAINTAINER (card) | CNCF PROJECT TEAM | SENT INVITE TO (email used) | SENT ON | LAST CHECKED | ERROR (REMOVE button left intact).
   - NOT ELIGIBLE FOR INVITES: MAINTAINER (card) | PROJECT TEAM (list every team they are a member of, each followed by (managed|un-managed)) | REASON FOR INELIGIBILITY: either "not on a managed team" OR "on a managed team but we couldn't find an LFX profile that connected their registered GitHub profile with an email address".

## Answers to my questions
- Keep the Status column on the invitations table: yes, "accepted" shows before the person is on their FOSSA team (poller marks accepted, then adds to team with backoff; team assignment pending/error shown in the label).
- Expiry is a FOSSA feature and still relevant: the poller (cmd/fossa-poller/main.go, fossaInviteTTL = 48h) re-sends invitations older than 48h and resets SentAt, so SENT ON = latest send. The web app's "Estimated time of expiry" hard-codes 72h, which disagrees with the poller's 48h; keep the column, fix to 48, rename e.g. "RE-SENT IF NOT ACCEPTED BY". Keep Status.
- No-email rows: "If an email is missing, and the maintainer is on a managed team, note the last time any type of LFX sync was done. And if it's more than a few minutes ago, present a button that checks the project again." Approved as front-end work using existing lfxLastSyncAt and the existing onRunLfxSync (staff only). Threshold: 10 minutes (my suggestion, accepted by "happy with your suggested changes"). Time is project-level (audit rows PROJECT_LFX_SYNC_*); the hourly all-project dot-project-sync job does not record a per-project time and does not copy emails, so it is not counted.
- Eligible table headings (I inferred; user said infer): checkbox | MAINTAINER (card) | CNCF PROJECT TEAM | CNCF REGISTERED EMAIL | INVITATION PENDING | SENT ON | LAST CHECKED | ERROR. Keep the table title as is (typo "ELIGABLE" stays; fixing it touches many BDD steps).
- Seeded data that renders the eligible table: Project Fossa Partial (Antonio, Renee, Alex, Diego) and Project Fossa Invites (Jun pending). scripts/run-local-web.sh reset drops the local schema, so not run; user was told.
- REPOS IMPORTED has no maintainers, so the "card first" rule cannot apply to it.
- Unmatched FOSSA team members (not in maintainer-d): card with no links plus a small "not in maintainer-d" note, since the Maintainerd Match column is removed.

## Constraints (repo)
- Web UI must work in light and dark (AGENTS.md); theme variables in globals.css.
- Commits signed (-s), "This is the change that..." messages, Co-Authored-By trailer.
- Never write the phrase "why it matters" (user's global CLAUDE.md).
- make test-web drops the schema of MD_DB_DSN: use a throwaway DSN (make ci-local handles this).
- Per-user memory must not be written in this repo; use spek-knowledge.
- Previous build: all of make ci-local passed on the branch.

## Code facts
- Card currently at web/src/components/GitHubIdentityCard.tsx (+ .module.css); handle helpers in web/src/utils/githubHandles.ts; CopyHandlesButton in web/src/components.
- Tables are in web/src/components/ProjectReconciliationCard.tsx (CNCF FOSSA TEAM, ACTIVE MAINTAINERS ELIGABLE FOR INVITATION, PENDING INVITATIONS, REPOS IMPORTED, NOT ELIGIBLE FOR INVITES). The page prop `teams` carries each team's `managed` flag; person.teams are names only.
- BDD: features/web/license_checker.feature and web/tests/steps/license_checker.steps.js (heading steps use exact column names; the GitHub header matched by prefix because it holds the copy button).

## Plan discovery (2026-12-07)
- Confirmed all data available front-end only (managed flag via `teams` prop by name, missingEmail/onManagedTeam flags, lfxLastSyncAt, onRunLfxSync staff-only). No back-end change needed. Record front-end-only constraint in plan architecture.
- Architecture drafted: helpers + in-place re-column; shared lfxSyncRunning; no back-end change.
- Components drafted.
- Data structures drafted (client-only helpers).
- Implementation detail drafted.
- Dependencies drafted.
- Testing approach drafted.
- Milestones drafted (3).
- Tasks drafted: 7 tasks (A rename, B helpers, C team table, D invites, E eligible/not-eligible, F re-check, G BDD). Flag: seed may lack a recent-sync fixture.
- Open question: BDD fixture for recent sync.
- Out of scope drafted.
- Verified/staged; fixed shell-command mentions in plan.md.
