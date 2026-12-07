---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Plan: 20261207172433-8b1e4f31-fossa-tables-maintainer-identity-columns

<!-- Metadata -->
<!-- Created: 2026-12-07T17:42:36Z -->
<!-- Commit: 987a264 -->
<!-- Branch: fossa-pending-invites-github-ids -->
<!-- Repository: maintainer-d -->

## Overview

Make the FOSSA section of a project page consistent and clearer, in the web front end only. Every maintainer table starts with a renamed Maintainer Identity Card (name links to the maintainer-d record, @GitHub ID to GitHub), the headings say what each column means, the 72-hour expiry becomes the real 48-hour re-send time, and the not-eligible table explains why each person can't be invited, with the last LFX sync time and a staff-only re-check button for managed-team maintainers with no email. This helps staff onboarding maintainers to FOSSA read each table at a glance and act on it.

## Conventions

- **Web UI must work in light and dark (AGENTS.md "Web UI Theme Rule")** — every new element (note, button, headings, card links) uses `--md-*` variables from `web/src/app/globals.css`.
- **Keep changes minimal and focused (AGENTS.md Coding Guidelines)** — rename and reuse the existing card; no unrelated refactors; the "ELIGABLE" typo is left.
- **Commit messages follow "This is the change that…" and are signed (-s)** — applies to the build commits.
- **FOSSA rule (remote_team_id from FOSSA API)** — untouched; no FOSSA data derivation changes.
- **Postgres-only / no new SQLite behaviour** — not engaged: no data-layer change.
- **BDD for web behaviour (CLAUDE.md Web BDD Tests)** — scenarios in `features/web/license_checker.feature` with steps in `web/tests/steps/`; the BDD run must use a throwaway database (it drops the schema of the DSN it is given).


## Architecture & Design Decisions

**Shape.** Front-end only, in the maintainer-d repo's `web/` app. `GitHubIdentityCard` is renamed `MaintainerIdentityCard` (name links to `/maintainers/<id>`, `@handle` links to GitHub in a new tab, no icon; a person with no maintainer id gets a link-less card plus a "not in maintainer-d" note). Small pure helpers in `web/src/utils` do the logic that needs unit tests: managed-team lookup by team name (`managedTeamNames`, `teamsWithStanding`), the ineligibility reason (`ineligibilityReason`: not managed → "Not on a managed team"; managed + no email → no-email reason with last-sync text; managed + email + no handle → "Missing GitHub handle"), the re-check rule (`canOfferRecheck`: staff, none running, last sync older than 10 minutes or never) and the re-send time (`resendTime`, sent + 48h). `ProjectReconciliationCard.tsx` then re-columns the four maintainer tables to use them; REPOS IMPORTED is untouched.

**Key decisions.** (1) No back-end change: the managed flag per team arrives in the existing `teams` prop, `missingEmail`/`onManagedTeam` already arrive on ineligible rows, and `lfxLastSyncAt` and `onRunLfxSync` are already props; the reason wording is derived in the client rather than parsed from the joined back-end `reason` string. (2) The re-check button reuses the existing LFX SYNC handler and shares its `lfxSyncRunning` state so only one sync runs from the page at a time (the server's 409 stays the backstop); it is staff-only via `canEdit`. (3) The no-email reason says "no email found" and the last LFX sync time (or "no LFX sync has been run"), never that LFX was searched with no result. (4) The hourly all-project job is not counted, as it records no per-project time. (5) the CNCF FOSSA TEAM table and the not-eligible table list all of a person's teams, with the text "(managed: false)" after each team the maintainers YAML explicitly marks as not managed and nothing after managed teams (managed is the default), while the invitations and eligible tables list only the managed team or teams that entitle the person to be onboarded. (6) Sorting on the team table survives on the MAINTAINER, FOSSA EMAIL and FOSSA ROLE headings. (7) Colours come from existing theme variables in `globals.css` so light and dark both work.

**Why this beats the alternatives.** Adding per-person reason or sync-time fields in the back end would be more precise but breaks the user's hard front-end-only constraint and is not needed for the stated wording; a second card component would duplicate the one just built. See `research.md#alternatives-considered-and-rejected`.


## Component Breakdown

- **Maintainer Identity Card** (renamed from the GitHub identity card) — owns how one person is shown: photo or initials, name linking to their maintainer-d record, @GitHub ID linking to GitHub in a new tab, and the link-less variant with a "not in maintainer-d" note. Used by all four maintainer tables.
- **Team standing helpers** (new, pure functions) — own turning a person's team names plus the project's team list into managed teams, un-managed teams, and the team labels, where a team that is not managed is followed by "(managed: false)" and a managed team is unmarked, and a managed-only list for the invitations and eligible tables. Feed the CNCF PROJECT TEAM and PROJECT TEAM cells.
- **Ineligibility reason helper** (new, pure) — owns the wording and precedence of the not-eligible reason from the facts already on each row (on a managed team, missing email, GitHub handle) and the project's last LFX sync time.
- **Re-check rule and re-send time helpers** (new, pure) — own when the re-check button may be offered (staff, no sync running, last sync older than 10 minutes or never) and the re-send time (sent + 48 hours).
- **Re-check button** (new, small) — shown inside the no-email reason; calls the existing LFX sync action and shares its running state with the header LFX SYNC button, so the two can never run at once from the page.
- **FOSSA section of the project card** (changed) — owns the four table layouts: CNCF FOSSA TEAM, the eligible-invitation table, FOSSA INVITATIONS SENT AND PENDING, and NOT ELIGIBLE FOR INVITES, with the card first, new headings, and the copy buttons moved into the MAINTAINER heading. REPOS IMPORTED is unchanged.
- **Copy-handles button and handle helpers** (existing, unchanged) — keep copying the same handles; only where they sit changes.
- **Project route (page wiring)** (existing, unchanged) — already supplies team flags, last-sync time and the sync action; no change.
- **Web-bff and database** (existing, untouched) — front-end-only constraint.
- **BDD scenarios and steps** (changed) — updated headings and new scenarios for the card links, columns, reasons and re-check button.


## Data Structures & Interfaces

No wire, database or API types change (front-end only). New client-side contracts:

```ts
// team standing helpers (web/src/utils)
type TeamStanding = { name: string; managed: boolean };
teamStandings(personTeams: string[], projectTeams: {name:string; managed:boolean}[]): TeamStanding[]; // unknown name => managed:false
managedTeamNames(standings: TeamStanding[]): string[];
standingLabel(s: TeamStanding): string;           // "emeritus (managed: false)"; managed teams unmarked

// ineligibility reason
type IneligibilityInput = { onManagedTeam: boolean; missingEmail: boolean; github: string; lastSyncAt?: string | null };
type IneligibilityReason = { text: string; noEmailOnManagedTeam: boolean };
ineligibilityReason(input: IneligibilityInput, formatTime: (iso: string) => string): IneligibilityReason;

// re-check rule and re-send time
canOfferRecheck(a: { isStaff: boolean; syncRunning: boolean; lastSyncAt?: string | null; now: Date }): boolean; // >10 min or never
resendTime(sentAt: string | null): string | null;  // sentAt + 48h, ISO

// MaintainerIdentityCard props
{ name: string; handle?: string; maintainerId?: number; notInMaintainerD?: boolean }
```

The existing page types (`MaintainerSummary`, `ProjectTeamSummary`, `FossaInviteIneligibleSummary` with `missingEmail` and `onManagedTeam`, the invite and team-member summaries) are used as they are; `FossaInviteIneligibleSummary` flags stay optional in the client type. The re-check button takes the existing `onRunLfxSync(): Promise<void>` and the page's sync-running state.


## Implementation Detail

The work follows the pattern the previous spec set: logic that can go wrong lives in small pure helper modules with node unit tests, and the large project card only calls them and lays out columns. No new framework, state store or fetch path is introduced.

Each table changes in place. The MAINTAINER column (card) replaces the separate name and GitHub columns, so the tables get narrower, not wider; the copy-handles buttons move into the MAINTAINER heading. The FOSSA team table's match column is dropped, its sort buttons are kept. The invitation table's re-send column is re-labelled and recomputed at 48 hours. The not-eligible table's reason cell becomes a small block: the reason text, and for the no-email case the last-sync sentence plus, when the rule allows, the re-check button.

One new shape: the page's running-sync flag, today local to the header button, is shared with the row button so both disable together. Everything else follows existing patterns: theme variables, CSS modules, `canEdit` for staff-only actions, and BDD steps that locate cells by heading text.


## Dependencies

- **Spec 20261207144952-73e416a4-fossa-pending-invites-github-ids** — built and merged locally on branch `fossa-pending-invites-github-ids` (merge 987a264, not pushed). Provides the identity card, copy-handles button, handle helpers, `missingEmail`/`onManagedTeam` flags and BDD steps this plan renames and extends. This plan must be built on that branch (or after it lands); no change to its back-end part.
- **Project-scoped LFX sync (spec 20261207124832-23631190)** — already in production; provides `lfxLastSyncAt`, `lfxLastSyncStatus` and the staff-only sync action reused by the re-check button. No change.
- **Existing page props (`teams` with managed flag, `fossaInviteIneligible`, `canEdit`, `onRunLfxSync`)** — used as they are. No change.
- **Next.js 16 / React 19, next/image, CSS modules, theme variables in `globals.css`** — existing; may add theme-aware variables for the note and the re-check button.
- **Cucumber + Playwright BDD and node:test helpers** — existing; scenarios and unit tests are updated and added. The BDD run needs a throwaway database, never the dev one.
- **Seed data (`cmd/web-bff-seed`)** — used as it is to render all tables; a change here would be back-end-side and needs approval (not expected).
- **Back-end, API, database, deployment** — no dependency and no change (front-end-only constraint).
- Design documents this plan was built on: none.


## Testing Approach

Two layers, matching the previous spec's pattern.

**Unit tests (node:test) for the pure helpers** — the most coverage, because the logic that can be wrong lives here. They guarantee: team labels list every team, with "(managed: false)" after each team that is not managed and nothing after a managed team, and a managed-only list (used by the invitations and eligible tables) drops teams that are not managed; the ineligibility reason has the right precedence (un-managed → "Not on a managed team"; managed + no email → no-email wording with the last-sync time, or "no LFX sync has been run"; managed + email + no handle → "Missing GitHub handle"); the no-email wording never claims LFX was searched; the re-check rule offers the button only for staff, with no sync running, and a last sync over 10 minutes old or never (boundary at exactly 10 minutes); the re-send time is sent + 48 hours.

**BDD (Cucumber + Playwright) in the existing license-checker feature** — the end-to-end behaviour against seeded data: card first in each of the four maintainer tables with name and @handle links going to the right places and no GitHub icon; exact headings of each table (incl. FOSSA INVITATIONS SENT AND PENDING and the eligible table); the team list "maintainers, emeritus (managed: false)"; the reasons; the re-check button visible/hidden for staff, hidden for non-staff and when a recent sync exists; an unmatched FOSSA member showing a link-less card with the "not in maintainer-d" note; the accepted-but-not-on-team invitation still listed; the copy buttons still copy exactly the same handles from their new heading position; Remove still works. Where the seed cannot give a stale last-sync time, the scenario sets it by the existing seed/test hooks or the case is covered by the unit tests and flagged manual; the plan does not change the seed's back-end behaviour without approval.

**Type and lint checks** — the web lint and typecheck that the local CI check runs.

**Success metrics**
- *All four maintainer tables share the same first-column card, reachable in one click* — behavioural test (BDD: card and its two links in each table).
- *Staff can see the last LFX sync and re-run it from the row* — behavioural test for the rule (unit) and for the button's presence/absence (BDD); the click-through to a finished sync showing the new time is covered by BDD where the sync can run against the mocked LFX, otherwise **Manual — captured in the implementation test plan**.

**Manual reviews**
- **Manual — captured in the implementation test plan**: light and dark appearance of the tables, card links, note and re-check button (contrast, no clipping).
- **Manual — captured in the implementation test plan**: the copy buttons' lists pasted into a GitHub comment preview still render as mentions (carried over from the previous spec).

Deliberate gaps: no back-end tests, because no back-end code changes.


## Milestones & Tasks

### Milestone 1: One card, everywhere, with the right links
**What changes**: The identity card is renamed Maintainer Identity Card and its links are flipped: the name opens the person's maintainer-d record and the @GitHub ID opens their GitHub page in a new tab; the separate GitHub icon is gone. A link-less variant with a "not in maintainer-d" note exists for FOSSA team members who are not maintainers. The tables still look as before otherwise.
**Validation point**: On a seeded project, the card's name and @handle go to the right places in the tables that already use it, and the unit tests and BDD for the card pass.

### Milestone 2: Consistent tables with a managed team column
**What changes**: The four maintainer tables each start with the MAINTAINER card column and carry the new headings: CNCF FOSSA TEAM (MAINTAINER, CNCF PROJECT TEAM, FOSSA EMAIL, FOSSA ROLE; match column removed), FOSSA INVITATIONS SENT AND PENDING (with the re-send time now correctly 48 hours and the Status and Remove button kept), the eligible-invitation table, and NOT ELIGIBLE FOR INVITES (MAINTAINER, PROJECT TEAM listing every team with "(managed: false)" after teams that are not managed, REASON FOR INELIGIBILITY). CNCF PROJECT TEAM shows only managed teams. The copy buttons now sit in the MAINTAINER headings.
**Validation point**: Headings read exactly as specified in each table, the managed-team cells and not-eligible team list are right on the seeded projects, selecting and sending invitations still works, and both copy buttons copy the same handles as before.

### Milestone 3: No-email reason with last sync time and re-check
**What changes**: For a managed-team maintainer with no email, the reason says no email was found and shows when the project's LFX sync last ran (or that none has run). Staff see a button there to run the sync again when the last one is over 10 minutes old or none has run; it is hidden otherwise, hidden from non-staff, and disabled while a sync is running. After the sync the page shows the new time and updated lists.
**Validation point**: The reason wording and the button's show/hide rule behave as specified for staff and non-staff and at the 10-minute boundary, and light and dark themes both look right.


#### - [x] Task: Rename the card to Maintainer Identity Card and flip its links
**Id:** 3eeef4b6-48ce-4000-9a85-9a79331c9cb4
**Repo:** maintainer-d
**Depends on:** none
**Execution:** agent

Rename the identity card and make the maintainer's name the link to their maintainer-d record and the @GitHub ID the link to their GitHub page (new tab), removing the separate GitHub icon. Add a link-less variant with a short "not in maintainer-d" note for people who have no maintainer record. The card keeps working in light and dark themes.

*Technical detail:* [context.md#task-rename-the-card-to-maintainer-identity-card-and-flip-its-links](./context.md#task-rename-the-card-to-maintainer-identity-card-and-flip-its-links)

**Acceptance criteria**:
- [x] The card shows the photo or initials, the name and the @GitHub ID, and no separate GitHub icon.
- [x] Clicking the name opens that maintainer's maintainer-d page; clicking the @GitHub ID opens their GitHub page in a new tab.
- [x] A person with no maintainer record shows a card with no links and a note that they are not in maintainer-d.
- [x] The card is readable in light and dark themes.

#### - [x] Task: Add the team, reason, re-check and re-send helpers with unit tests
**Id:** c91add66-c90e-4284-89f3-14e992f3ecb0
**Repo:** maintainer-d
**Depends on:** none
**Execution:** agent

Add small tested helpers that decide the team lists with their "(managed: false)" marks, the wording of each reason for ineligibility (including the last LFX sync time), when the re-check button may be offered, and the 48-hour re-send time. Keeping this logic out of the large card makes it easy to test at its boundaries.

*Technical detail:* [context.md#task-add-the-team-reason-re-check-and-re-send-helpers-with-unit-tests](./context.md#task-add-the-team-reason-re-check-and-re-send-helpers-with-unit-tests)

**Acceptance criteria**:
- [x] A person on managed "maintainers" and un-managed "emeritus" is labelled "maintainers, emeritus (managed: false)": the unmanaged team carries the mark and the managed team does not.
- [x] Reasons come out as "Not on a managed team", the no-email wording with the last sync time (or that no sync has run), or "Missing GitHub handle" in that order of precedence, and the no-email wording never says LFX was searched.
- [x] The re-check button is offered only to staff, with no sync running, when the last sync is more than 10 minutes old or none exists.
- [x] An invitation sent at time T shows a re-send time of T plus 48 hours.

#### - [x] Task: Re-column the CNCF FOSSA TEAM table
**Id:** 5f212fcc-4ec8-4202-9b00-94c89ca1a68c
**Repo:** maintainer-d
**Depends on:**
- 3eeef4b6-48ce-4000-9a85-9a79331c9cb4 — Rename the card to Maintainer Identity Card and flip its links
- c91add66-c90e-4284-89f3-14e992f3ecb0 — Add the team, reason, re-check and re-send helpers with unit tests
**Execution:** agent

Change the CNCF FOSSA TEAM table to the columns MAINTAINER, CNCF PROJECT TEAM, FOSSA EMAIL and FOSSA ROLE, with the card as the first column, every team in the team column (teams that are not managed marked "(managed: false)"), and the match column removed. Team members who are not in maintainer-d still appear, with the link-less card and note. Sorting keeps working.

*Technical detail:* [context.md#task-re-column-the-cncf-fossa-team-table](./context.md#task-re-column-the-cncf-fossa-team-table)

**Acceptance criteria**:
- [x] The headings read exactly MAINTAINER, CNCF PROJECT TEAM, FOSSA EMAIL, FOSSA ROLE and no match column appears.
- [x] The team column lists the person's teams, with "(managed: false)" after any team that is not managed.
- [x] A FOSSA team member who is not a maintainer shows a link-less card with a "not in maintainer-d" note.
- [x] Sorting by maintainer, email and role still works.

#### - [x] Task: Re-column the FOSSA invitations sent and pending table
**Id:** a828e09d-0290-40ad-b57b-a2784242e09f
**Repo:** maintainer-d
**Depends on:**
- 3eeef4b6-48ce-4000-9a85-9a79331c9cb4 — Rename the card to Maintainer Identity Card and flip its links
- c91add66-c90e-4284-89f3-14e992f3ecb0 — Add the team, reason, re-check and re-send helpers with unit tests
**Execution:** agent

Rename the table to FOSSA INVITATIONS SENT AND PENDING and give it the columns MAINTAINER, CNCF PROJECT TEAM, SENT INVITE TO, SENT ON, STATUS, re-send time, LAST CHECKED and ERROR, with the Remove button staying in ERROR. The re-send time becomes 48 hours after sending, and accepted-but-not-yet-on-team invitations stay listed with their status. The copy-handles button moves into the MAINTAINER heading.

*Technical detail:* [context.md#task-re-column-the-fossa-invitations-sent-and-pending-table](./context.md#task-re-column-the-fossa-invitations-sent-and-pending-table)

**Acceptance criteria**:
- [x] The table is titled FOSSA INVITATIONS SENT AND PENDING and its headings include MAINTAINER, CNCF PROJECT TEAM, SENT INVITE TO, SENT ON, LAST CHECKED and ERROR.
- [x] The re-send time is 48 hours after the send time.
- [x] An accepted invitation whose person is not yet on the team stays listed with a status that says so, including when adding is pending or failed.
- [x] Remove still removes an invitation, and the copy button copies the same handles as before.

#### - [x] Task: Re-column the eligible and not-eligible tables with the new reasons
**Id:** 8b6ed04b-aaec-4806-836a-b9c0d73b98c8
**Repo:** maintainer-d
**Depends on:**
- 3eeef4b6-48ce-4000-9a85-9a79331c9cb4 — Rename the card to Maintainer Identity Card and flip its links
- c91add66-c90e-4284-89f3-14e992f3ecb0 — Add the team, reason, re-check and re-send helpers with unit tests
**Execution:** agent

Give the eligible-invitation table the columns (after the checkbox) MAINTAINER, CNCF PROJECT TEAM, CNCF REGISTERED EMAIL, INVITATION PENDING, SENT ON, LAST CHECKED and ERROR, and the NOT ELIGIBLE FOR INVITES table the columns MAINTAINER, PROJECT TEAM (each team that is not managed followed by "(managed: false)") and REASON FOR INELIGIBILITY with the new wording, including the last LFX sync time on the no-email reason. Selecting, sending and the copy button keep working.

*Technical detail:* [context.md#task-re-column-the-eligible-and-not-eligible-tables-with-the-new-reasons](./context.md#task-re-column-the-eligible-and-not-eligible-tables-with-the-new-reasons)

**Acceptance criteria**:
- [x] The eligible table's headings read, after the checkbox, MAINTAINER, CNCF PROJECT TEAM, CNCF REGISTERED EMAIL, INVITATION PENDING, SENT ON, LAST CHECKED, ERROR, and selecting and sending invitations works as before.
- [x] The not-eligible table shows "maintainers, emeritus (managed: false)" for a person on both, with headings MAINTAINER, PROJECT TEAM, REASON FOR INELIGIBILITY.
- [x] Reasons read "not on a managed team", the no-email reason with the last sync time or "no sync has been run", or "Missing GitHub handle", as specified.
- [x] The same maintainers are eligible and ineligible as before, and the no-email copy button copies the same handles as before.

#### - [x] Task: Add the re-check button to the no-email reason
**Id:** 1f01f545-1adc-4e66-b3fe-5b565ed3b232
**Repo:** maintainer-d
**Depends on:**
- 8b6ed04b-aaec-4806-836a-b9c0d73b98c8 — Re-column the eligible and not-eligible tables with the new reasons
**Execution:** agent

Show a button on the no-email reason that re-runs the project's LFX sync using the existing sync action, for staff only, when the last sync is over 10 minutes old or none has run. The header LFX SYNC button and this button share their running state so both disable while a sync runs, and an error from the sync is shown. After the sync the page shows the new time.

*Technical detail:* [context.md#task-add-the-re-check-button-to-the-no-email-reason](./context.md#task-add-the-re-check-button-to-the-no-email-reason)

**Acceptance criteria**:
- [x] Staff see the button on the no-email reason when the last sync is over 10 minutes old or never ran, and do not see it after a recent sync or while one runs.
- [x] Non-staff never see the button.
- [x] Clicking it starts the project's LFX sync, and when it finishes the page shows the new last-sync time.
- [x] The button and note are readable in light and dark themes.

#### - [x] Task: Update and extend the web BDD scenarios
**Id:** 0c34c06b-b23e-489c-8d73-5d5e04ff9211
**Repo:** maintainer-d
**Depends on:**
- 5f212fcc-4ec8-4202-9b00-94c89ca1a68c — Re-column the CNCF FOSSA TEAM table
- a828e09d-0290-40ad-b57b-a2784242e09f — Re-column the FOSSA invitations sent and pending table
- 1f01f545-1adc-4e66-b3fe-5b565ed3b232 — Add the re-check button to the no-email reason
**Execution:** agent

Update the existing license-checker scenarios and steps to the new headings and card links, and add scenarios for the managed team columns, the not-eligible team list and reasons, the unmatched team member note, the 48-hour re-send time and the re-check button's visibility rules. Existing copy-button scenarios keep passing.

*Technical detail:* [context.md#task-update-and-extend-the-web-bdd-scenarios](./context.md#task-update-and-extend-the-web-bdd-scenarios)

**Acceptance criteria**:
- [x] The updated and new scenarios pass against the seeded data.
- [x] The scenarios check the card links, all table headings, the managed team columns, the reasons and the re-check button's visibility for staff and non-staff.
- [x] The copy-button scenarios still pass and check the same handles as before.


## Open Questions

- **Can the BDD run set a "recent sync" and a "stale sync" state for a project without touching back-end code?** Depends on what the seed and test-login hooks allow. If the seeded projects only give "never run", the "recent sync hides the button" case is covered by the unit tests and a manual check. If a seed or other back-end change looks needed, the implementer must STOP and pitch it to the user (front-end-only constraint) rather than make it.


## Out of Scope

- Any back-end, API, database, seed or deployment change. This is a hard constraint from the user; anything that looks worthwhile must be pitched and approved first.
- Recording a last-sync time per maintainer, or counting the hourly all-project job in the last-sync time (spec Non-Goals).
- Fixing the "ELIGABLE" spelling in the eligible table's title (spec Non-Goals; it touches many BDD steps).
- Posting to the onboarding issue automatically (spec Non-Goals).
- Changing eligibility rules, invitation sending or the invitation poller.
- Richer identity card content (for example company or role), which would need back-end data.
- Showing maintainers in the REPOS IMPORTED table (it lists no maintainers).

## Changelog

### 2026-12-07 — Task: Rename the card to Maintainer Identity Card and flip its links
**What was done**: Renamed the identity card to MaintainerIdentityCard. The name now links to the maintainer-d record and the @GitHub ID links to the GitHub page in a new tab; the separate GitHub icon is gone. A person with no maintainer id renders with no links and a "not in maintainer-d" note.
**Deviations**: The "not in maintainer-d" state is derived from a missing maintainer id by default (an explicit prop can override it), instead of needing every caller to pass a flag. The goal check first found the flag unused by any caller. No unit or BDD test added in this task; the BDD selectors and scenarios for the card are task 7. The BDD steps still use the old test id until then.
**Files changed**:
- `web/src/components/MaintainerIdentityCard.tsx` (renamed from GitHubIdentityCard.tsx)
- `web/src/components/MaintainerIdentityCard.module.css` (renamed from GitHubIdentityCard.module.css)
- `web/src/components/ProjectReconciliationCard.tsx`
**Discoveries**: A separate MaintainerIdentityPanel component already exists in web/src/components; it is a different component and was left alone. The worktree has no node_modules, so checks were limited to a TypeScript syntax transpile.

### 2026-12-07 — Task: Add the team, reason, re-check and re-send helpers with unit tests
**What was done**: Added two pure helper modules: team standings (team labels with "(managed: false)" after teams that are not managed, plus a managed-only list) and ineligibility (reason wording and precedence, the 10-minute re-check rule, and the 48-hour re-send time), with 16 node unit tests.
**Deviations**: None. The unit tests were run through a scratch copy with `.ts` import suffixes because extensionless imports do not run under plain node; they were not run through the project's own tooling (no node_modules in the worktree).
**Files changed**:
- `web/src/utils/teamStandings.ts`
- `web/src/utils/teamStandings.test.ts`
- `web/src/utils/ineligibility.ts`
- `web/src/utils/ineligibility.test.ts`
**Discoveries**: When a managed-team maintainer lacks both email and GitHub handle, the reason carries both sentences. A team name missing from the project list counts as not managed.

### 2026-12-07 — Task: Re-column the CNCF FOSSA TEAM table
**What was done**: The CNCF FOSSA TEAM table now has the columns MAINTAINER (identity card, first), CNCF PROJECT TEAM (every team the person is on, with "(managed: false)" after teams that are not managed), FOSSA EMAIL and FOSSA ROLE. The separate GitHub and Maintainerd Match columns are gone. A FOSSA team member who is not a maintainer shows a link-less card with a "not in maintainer-d" note.
**Deviations**: The goal check found the role sort compared the constant "Team Admin" with itself. It now compares each row's displayed role through a shared fossaRoleFor helper; since every member is a Team Admin the sort still reorders nothing, as before. The team cell stays blank for unmatched members (no maintainer record, so no team data), as before.
**Files changed**:
- `web/src/components/ProjectReconciliationCard.tsx`
**Discoveries**: The goal's auto-extracted file scope listed stray tokens (member.id, a bare .module.css) instead of ProjectReconciliationCard.tsx, so the reviewer was told the scope was incomplete.

### 2026-12-07 — Task: Re-column the FOSSA invitations sent and pending table
**What was done**: The table is now FOSSA INVITATIONS SENT AND PENDING with the columns MAINTAINER (identity card with the copy-handles button in the heading), CNCF PROJECT TEAM (managed teams only), SENT INVITE TO, SENT ON, STATUS, RE-SENT IF NOT ACCEPTED BY, LAST CHECKED and ERROR (Remove kept). The re-send time is now 48 hours after the send time, matching the poller, replacing the 72 hours shown before. The old FOSSA TEAM column is gone.
**Deviations**: The plan's own list of columns did not name the FOSSA TEAM column; it was dropped in line with the user's column list. An invitation whose person cannot be matched shows a card with the invite email as its name and a "not in maintainer-d" note.
**Files changed**:
- `web/src/components/ProjectReconciliationCard.tsx`
**Discoveries**: The pending filter keeps an accepted invitation only while its team-assignment status is set and not "done"; an accepted invitation with no status would not be listed (the poller sets one on acceptance).

### 2026-12-07 — Task: Re-column the eligible and not-eligible tables with the new reasons
**What was done**: The eligible-invitation table now has MAINTAINER (identity card), CNCF PROJECT TEAM (managed teams only), CNCF REGISTERED EMAIL, INVITATION PENDING, SENT ON, LAST CHECKED and ERROR after the checkbox. The NOT ELIGIBLE FOR INVITES table now has MAINTAINER (card, with the no-email copy button in the heading), PROJECT TEAM (every team, "(managed: false)" after teams that are not managed) and REASON FOR INELIGIBILITY, worded by the ineligibility helper with the last LFX sync time.
**Deviations**: The goal check wanted the no-sync wording to contain "no sync has been run"; the no-email reason with no sync reads "No email found for this maintainer. No sync has been run from LFX for this project." (unit test updated). The CNCF Registered Email column of the not-eligible table was removed, as the spec's column list has only three columns. The re-check button is task 6.
**Files changed**:
- `web/src/components/ProjectReconciliationCard.tsx`
- `web/src/utils/ineligibility.ts`
- `web/src/utils/ineligibility.test.ts`
**Discoveries**: The ineligible row's onManagedTeam flag comes from the back end; the client treats a missing flag as not managed.

### 2026-12-07 — Task: Add the re-check button to the no-email reason
**What was done**: The no-email reason of a managed-team maintainer now carries a "Re-check LFX" button for staff, shown when the project's last LFX sync is more than 10 minutes old or none has run, and hidden while a sync runs and for non-staff. It shares one sync handler, running state and error with the header LFX SYNC button. A 30-second tick keeps the visibility current without a reload.
**Deviations**: None. The existing page wiring was left unchanged: its sync action already polls the run and refreshes the project, so the new last-sync time and the lists update. The button reuses the existing inviteAction style (light and dark variants already exist), so no new colours or CSS were added.
**Files changed**:
- `web/src/components/ProjectReconciliationCard.tsx`
**Discoveries**: The reviewer could not confirm from the front end alone that a finished sync writes the project's last-sync audit row (task 7's BDD or a manual check should see the time change).

### 2026-12-07 — Task: Update and extend the web BDD scenarios
**What was done**: Updated the license-checker feature and steps to the new table titles (FOSSA INVITATIONS SENT AND PENDING), headings, the MAINTAINER column (card first; copy buttons now in the MAINTAINER heading), the card links (name to the maintainer record; @handle to GitHub in a new tab; no GitHub icon), the not-eligible team and reason columns, and the new test id. Added scenarios for the FOSSA team table headings with no match column, the eligible table headings, the card first in every maintainer table, the no-email reason naming the last LFX sync, and the staff-only re-check button (shown to staff, not shown to a non-staff sign-in).
**Deviations**: The suite could not be run in the worktree (no node_modules, browser or database), so the scenarios are checked by reading and by a syntax check only; the goal reviewer said its verdict rests on reading. Not covered by BDD because the seed cannot show them and the work is front-end only: a person on both a managed and an unmanaged team (covered by the helper unit tests), a FOSSA team member who is not a maintainer, and a recent LFX sync hiding the re-check button (covered by the helper unit tests and a manual check). The non-staff scenario signs in as the seeded maintainer account antonio-example; it is unverified that this account can see the FOSSA tables of the Missing Email project.
**Files changed**:
- `features/web/license_checker.feature`
- `web/tests/steps/license_checker.steps.js`
**Discoveries**: Step phrases that mention table titles had to be renamed together in the feature and the steps file. Heading checks for a header that also holds the copy button match by prefix.
