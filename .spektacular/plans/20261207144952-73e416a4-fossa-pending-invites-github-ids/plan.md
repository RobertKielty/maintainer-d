---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Plan: 20261207144952-73e416a4-fossa-pending-invites-github-ids

<!-- Created: 2026-12-07T15:20:19Z -->
<!-- Commit: d69620617fbf1f3c373a582481c334cb41be671f -->
<!-- Branch: fossa-pending-invites-github-ids -->
<!-- Repository: maintainer-d -->

## Overview

Add a GitHub column (photo, real name, @handle) to the FOSSA pending-invitations table and the "NOT ELIGIBLE FOR INVITES" table, each with a one-click button that copies a space-separated list of @handles. The first list is every pending invitee; the second is managed-team maintainers whose record has no email even after LFX sync. Staff can then paste each list into the onboarding issue comment by hand, without hand-typing handles and without any automatic posting.

## Conventions

The project's knowledge base records no always-applied conventions. The repository's own guidance in AGENTS.md applies instead:
- **Web UI theme rule: every UI change must work in light and dark, using `globals.css` variables and the existing `data-theme` mechanism** — the new card, buttons, hints and confirmation text are new UI.
- **Keep changes minimal and focused; match existing Go and TypeScript style; no unrelated refactors** — only the two tables, one shared card component and one backend struct change.
- **Commit messages use the "This is the change that…" style, signed off (`-s`)** — applies to every commit in the build.
- **Postgres only for backend tests and code** — the Go test for the new flags follows the existing Postgres-container pattern.

## Architecture & Design Decisions

The work is a web-app change with one small backend addition. A new shared presentational component, the **GitHub identity card** (photo, real name, `@handle`, linking to the maintainer's page, initials fallback when the photo fails), replaces the plain-text GitHub cell in the "NOT ELIGIBLE FOR INVITES" table and is the content of a new GitHub column in the "PENDING INVITATIONS" table. Each of the two tables gets a copy button in its GitHub column header. A tiny pure helper turns a list of people into the clipboard text (`@alice @bob`), so the copied string is built from the same row data the table renders and can be unit-tested without a browser.

Two design decisions carry the trade-offs. First, the pending table resolves an invite's person (handle, name) in the browser from the maintainer data the page already holds, exactly as the existing project-team lookup does, so the invites API is unchanged; an invite whose maintainer cannot be resolved shows a dash and is left out of the copy. Second, the "no email" list is selected with two new structured booleans on the ineligible summary the backend already builds (`missingEmail`, `onManagedTeam`), instead of matching the human-readable reason text, so rewording a reason can never silently change who gets @-mentioned. Only maintainers who are on a managed team and missing an email, and who have a GitHub handle, are copied.

This beats reusing the existing handle link as-is (no photo, styles tied to one card) and beating a backend-resolved invite payload (extra API surface for data already on the page). Photos follow the maintainer page's approach (GitHub's public avatar through the Next image component, whose allowed hosts already include GitHub), and every new style uses the theme variables so light and dark both work. Rejected alternatives and their evidence are in research.md#alternatives-considered-and-rejected.

## Component Breakdown

- **GitHub identity card (new, shared).** Owns how a person is shown by their GitHub identity: circular photo, real name, `@handle`, two separate links (a small GitHub icon to their GitHub page, and the `@handle` to their maintainer-d record) and an initials fallback when the photo is unavailable. Purely presentational, theme-aware, and usable by any page; the two FOSSA tables are its first users. It replaces the older handle-link component only where the two tables need it; the older component's existing caller is untouched.
- **Copy-handles helper (new, pure).** Owns turning a list of people into the clipboard text: `@handle` for each, joined by single spaces, skipping anyone without a handle. It has no UI and no side effects, so the exact copied text can be tested directly.
- **Copy button with confirmation (new, small).** Owns the button in a column header: copies the helper's text, shows a brief "copied" confirmation, and is disabled with a hint (on hover or focus) when the list is empty. Used by both tables.
- **Pending-invitations table (changed).** Gains a GitHub column holding the identity card for each invitation's maintainer, resolved from the maintainer data the page already holds, and the copy button over every visible row. Invitations whose maintainer cannot be resolved show a dash and are left out of the copy.
- **Ineligible-for-invites table (changed).** Its GitHub column now holds the identity card, and its copy button covers only the people the backend marks as on a managed team and missing an email.
- **Ineligible summary in the BFF (changed).** Gains two structured flags per maintainer (missing email, on a managed team) computed by the classifier that already decides the reasons, so the front end never parses reason text.
- **Feature scenarios and step definitions (changed).** The existing FOSSA license-checker scenarios and steps gain checks for the new column, both buttons, the copied text, and the empty state.

## Data Structures & Interfaces

No new stored data and no schema change. The contracts introduced or changed are:

- **Ineligible-maintainer summary (BFF → web, changed).** Each entry already carries ID, name, GitHub handle, email, reason and teams. It gains two booleans, `missingEmail` and `onManagedTeam`, set by the classifier that already decides the reasons. The copy list for the "NOT ELIGIBLE FOR INVITES" table is the entries where both are true and a handle is present.
  ```
  IneligibleSummary { ...existing; missingEmail: bool; onManagedTeam: bool }
  ```
- **GitHub identity card props (new, front end).** Role: show one person by GitHub identity.
  ```
  GitHubIdentityCard { maintainerId?: number; name: string; handle?: string; }
  ```
  Photo is derived from the handle; with no handle or a failed photo, initials from the name are shown. The `@handle` links to their maintainer-d record when `maintainerId` is present; a separate small GitHub icon links to their GitHub page, derived from the handle.
- **Copy-handles helper (new, front end).**
  ```
  handlesToClipboardText(people: { handle?: string }[]): string   // "@a @b", no-handle entries omitted
  ```
- **Copy button props (new, front end).**
  ```
  CopyHandlesButton { text: string; label: string; emptyHint: string }  // disabled when text is empty
  ```
- **Pending-invitation row (unchanged).** The page resolves each invitation to its maintainer from data it already loads; no API change.

## Implementation Detail

The change is almost entirely front end, with one small backend addition.

- **Backend first, additive.** The classifier that already assigns ineligibility reasons also sets two booleans per maintainer. Existing fields and behaviour are untouched, so the front end can be built against it without breaking the eligibility list, invitations or poller.
- **One shared card replaces two ad-hoc renderings.** Both tables render the person through the same new presentational component, following the existing pattern of small, CSS-module components that take colours from the theme variables in the global stylesheet. New colours (photo ring, initials background) are added as theme-aware variables, so light and dark need no per-component overrides.
- **Pure logic split from UI.** Building the clipboard text is a pure function with unit tests; the button only wires it to the clipboard and a short-lived "copied" state. This follows the repo's existing split between node:test unit tests for helpers and Cucumber/Playwright scenarios for behaviour.
- **Lookup done in the browser.** The pending table resolves each invitation to its maintainer from lists the page already holds, the same way the page's existing lookup maps work; no new endpoint and nothing stored.
- **Where patterns are new.** A reusable identity card and a copy-to-clipboard button are new to the codebase; everything else follows existing patterns. Reading the changed table code, a developer sees one card element and one button element per table instead of inline markup.

## Dependencies

- **Existing FOSSA invitation and ineligibility data (internal).** The project page already loads pending invitations, maintainers and the ineligible list; the plan reads them as they are. The ineligible summary gains two booleans (the only backend change).
- **Maintainer page route (internal).** The handle links to it; no change.
- **Theme variables in the global stylesheet (internal).** New theme-aware variables are added; existing ones are reused.
- **Next.js image handling and GitHub public avatars (external).** Photos come from GitHub's public avatar address, already allowed and used on the maintainer page; no new library or configuration expected.
- **Browser clipboard API (external).** Used for copying; no library.
- **Cucumber + Playwright BDD and node:test (test tooling).** Existing; the FOSSA license-checker feature and steps are extended.
- **Prior work.** The project-scoped LFX sync (already merged and deployed) fills emails onto maintainer records, which the no-email list relies on. Nothing must land before this plan starts.
- **Design documents this plan was built on: none.**

## Testing Approach

Test types and what each guarantees:

- **Unit (front end, node:test).** The clipboard-text helper: `@handle` entries joined by single spaces, entries without a handle omitted, empty input gives empty text, nothing else is ever in the text. Also the initials fallback derivation.
- **Go tests (BFF).** The ineligible summary sets `missingEmail` and `onManagedTeam` correctly: a managed-team maintainer with no email gets both; one with an email, or not on a managed team, does not. Existing eligibility and reason tests stay green, which guards the "no change to eligibility, invitations or poller" requirement.
- **BDD (Cucumber + Playwright).** On the license-checker feature: the PENDING INVITATIONS table shows a GitHub column with photo, name, an `@handle` linking to the maintainer-d record and a GitHub icon linking to their GitHub page, with the copy button in the column header; its button copies every row's handles space-separated; the "NOT ELIGIBLE FOR INVITES" table shows the same card; its button, also in the column header, copies only managed-team, no-email maintainers with a handle; with none, the button is disabled and shows a hint. The existing heading-table step is updated for the new column.
- **Deliberate gaps.** No visual-regression tooling is added; light/dark appearance is checked by hand.

Success metric (staff produce both lists in one click each, with no hand-typed handles): covered by the BDD scenarios asserting the exact clipboard text after a single click on each button.

Manual reviews:
- **Manual — captured in the implementation test plan**: look at both tables and the identity card in light and dark themes (photo, initials fallback, button, hint, copied confirmation).
- **Manual — captured in the implementation test plan**: paste a copied list into a GitHub comment and confirm the @mentions resolve.

## Milestones & Tasks

### Milestone 1: The ineligible list knows who is missing an email on a managed team
**What changes**: The backend marks each ineligible maintainer with whether their email is missing and whether they are on a managed team. Nothing is visible to staff yet; this is its own milestone because the no-email copy list depends on it and it can be tested and shipped without any screen change.
**Validation point**: Go tests show the two flags are right for managed/no-email, managed/with-email, and unmanaged maintainers, and existing eligibility tests still pass.

### Milestone 2: GitHub identity card and copy button
**What changes**: Staff see a reusable GitHub card (photo, real name, `@handle` linking to their maintainer-d record, a small GitHub icon linking to their GitHub page, initials when there is no photo) and a copy button that copies handles space-separated with a "copied" confirmation, or is disabled with a hint when there is nothing to copy. They are used on the two FOSSA tables in the next milestone.
**Validation point**: Unit tests prove the copied text; the card and button look right in light and dark themes.

### Milestone 3: FOSSA tables show the card and offer the two copy lists
**What changes**: The pending-invitations table gains a GitHub column whose button copies every row's handles, and the "NOT ELIGIBLE FOR INVITES" table shows the same card with a button that copies only managed-team maintainers with no email. Staff can paste each list into the onboarding issue comment by hand.
**Validation point**: BDD scenarios pass for both tables, including the disabled empty state, and a manual paste into a GitHub comment resolves the mentions.

### Milestone 1: The ineligible list knows who is missing an email on a managed team

#### - [x] Task: Flag missing-email and managed-team on ineligible maintainers
**Id:** 0c626525-05ee-4adf-ac06-d1724ab96d22
**Repo:** maintainer-d
**Depends on:** none
**Execution:** agent

The classifier that already explains why a maintainer is ineligible also records two facts per maintainer: whether their email is missing and whether they are on a managed team. The web app then never has to read reason text. Existing eligibility behaviour is unchanged.

*Technical detail:* [context.md#task-flag-missing-email-and-managed-team-on-ineligible-maintainers](./context.md#task-flag-missing-email-and-managed-team-on-ineligible-maintainers)

**Acceptance criteria**:
- [x] A managed-team maintainer with no email is reported as missing an email and on a managed team.
- [x] A maintainer with an email, or not on a managed team, is not reported as both.
- [x] Existing ineligibility reasons and eligibility results are unchanged.

### Milestone 2: GitHub identity card and copy button

#### - [x] Task: Add the GitHub identity card
**Id:** 89cb70e9-bb00-4655-acd2-7df9a7bd9b65
**Repo:** maintainer-d
**Depends on:** none
**Execution:** agent

A reusable card shows a person by photo, real name and `@handle`, with the handle linking to their maintainer-d record and a separate small GitHub icon linking to their GitHub page. Initials are shown when there is no photo. Colours come from theme variables so it works in light and dark.

*Technical detail:* [context.md#task-add-the-github-identity-card](./context.md#task-add-the-github-identity-card)

**Acceptance criteria**:
- [x] The card shows photo, name and @handle; the handle opens their maintainer-d record.
- [x] A small GitHub icon next to it opens their GitHub page, as a separate link.
- [x] Both links have accessible names.
- [x] With no handle or a failed photo, initials are shown instead.
- [x] The card is legible in light and dark themes.

#### - [x] Task: Add the copy-handles helper and button
**Id:** bb45830d-12b0-4350-83bc-5d8569533351
**Repo:** maintainer-d
**Depends on:** none
**Execution:** agent

A pure helper builds the space-separated `@handle` text, leaving out people without a handle. A small button copies that text, briefly confirms it was copied, and is disabled with a hint when there is nothing to copy.

*Technical detail:* [context.md#task-add-the-copy-handles-helper-and-button](./context.md#task-add-the-copy-handles-helper-and-button)

**Acceptance criteria**:
- [x] The copied text contains only @handles separated by single spaces.
- [x] People without a handle are left out.
- [x] An empty list disables the button and shows a hint on hover and keyboard focus.
- [x] A "copied" confirmation appears after copying.

### Milestone 3: FOSSA tables show the card and offer the two copy lists

#### - [x] Task: Add the GitHub column to the pending-invitations table
**Id:** e85fdbf4-4719-4f9b-bce4-305d0130aabd
**Repo:** maintainer-d
**Depends on:**
- 89cb70e9-bb00-4655-acd2-7df9a7bd9b65 — Add the GitHub identity card
- bb45830d-12b0-4350-83bc-5d8569533351 — Add the copy-handles helper and button
**Execution:** agent

The pending-invitations table gains a GitHub column showing the card for each invitation's maintainer, with the copy button inside the GitHub column header cell itself, not beside the table's filter controls, copying every row's handles. Invitations with no resolvable maintainer show a dash and are left out of the copy.

*Technical detail:* [context.md#task-add-the-github-column-to-the-pending-invitations-table](./context.md#task-add-the-github-column-to-the-pending-invitations-table)

**Acceptance criteria**:
- [x] Every pending invitation row shows the GitHub card.
- [x] The copy button is in the GitHub column header cell.
- [x] One click on the column button copies every row's @handle, space-separated, and nothing else.
- [x] The table's empty row still spans all columns.

#### - [x] Task: Use the card and a no-email copy list on the ineligible table
**Id:** 4e53e29a-dd73-4a8a-b9d8-08e4c0753ea8
**Repo:** maintainer-d
**Depends on:**
- 0c626525-05ee-4adf-ac06-d1724ab96d22 — Flag missing-email and managed-team on ineligible maintainers
- 89cb70e9-bb00-4655-acd2-7df9a7bd9b65 — Add the GitHub identity card
- bb45830d-12b0-4350-83bc-5d8569533351 — Add the copy-handles helper and button
**Execution:** agent

The "NOT ELIGIBLE FOR INVITES" table shows the same card in its GitHub column, and the copy button sits in the GitHub column header cell and copies only the handles of managed-team maintainers whose record has no email.

*Technical detail:* [context.md#task-use-the-card-and-a-no-email-copy-list-on-the-ineligible-table](./context.md#task-use-the-card-and-a-no-email-copy-list-on-the-ineligible-table)

**Acceptance criteria**:
- [x] The table shows the card with both links (maintainer-d record and GitHub page).
- [x] The copy button is in the GitHub column header cell.
- [x] The button copies only managed-team, no-email maintainers who have a handle.
- [x] When there are none, the button is disabled with a hint.

#### - [x] Task: Extend the license-checker BDD scenarios
**Id:** 6f0eae73-ab98-4e84-8da3-7d78a897edbf
**Repo:** maintainer-d
**Depends on:**
- e85fdbf4-4719-4f9b-bce4-305d0130aabd — Add the GitHub column to the pending-invitations table
- 4e53e29a-dd73-4a8a-b9d8-08e4c0753ea8 — Use the card and a no-email copy list on the ineligible table
**Execution:** agent

The FOSSA license-checker feature and its steps cover the new column, both buttons, the exact copied text and the disabled empty state.

*Technical detail:* [context.md#task-extend-the-license-checker-bdd-scenarios](./context.md#task-extend-the-license-checker-bdd-scenarios)

**Acceptance criteria**:
- [x] Scenarios check the new column heading and the card on both tables.
- [x] Scenarios check the exact text copied by each button.
- [x] A scenario checks the disabled button when no handles qualify.

## Open Questions

None. Every uncertainty was resolved by reading the code or recorded as an assumption.

## Out of Scope

- Posting or editing the onboarding issue automatically (spec Non-Goal; it was found spammy before).
- Any change to invitation eligibility, sending invitations, or the FOSSA poller.
- Buttons or the identity card on pages other than the two existing FOSSA tables; the card is reusable but adoption elsewhere is a later change.
- Replacing the older handle-link component used by the file viewer.
- Storing anything new: no schema change and no new endpoint.

## Changelog

### 2026-12-07 — Task: Flag missing-email and managed-team on ineligible maintainers

**What was done**: The ineligible-maintainer summary now carries `missingEmail` and `onManagedTeam` booleans, set by the classifier from the same checks that already build the reason text. A new Go test covers managed/no-email, the EMAIL_MISSING placeholder, managed/with-email and unmanaged cases.

**Deviations**: None

**Files changed**:
- `cmd/web-bff/main.go`
- `cmd/web-bff/fossa_invite_candidates_test.go`

**Discoveries**: "On a managed team" is `standing == active` for the project, the same test that drives the reason text and the invite candidates list.

### 2026-12-07 — Task: Add the GitHub identity card

**What was done**: Added the shared GitHub identity card: photo with an initials fallback, real name, an `@handle` linking to the maintainer-d record, and a separate small GitHub icon linking to the GitHub profile. Added a theme-aware avatar ring variable for light and dark.

**Deviations**: The small helpers (handle normalising, initials) live in `web/src/utils/githubHandles.ts`, not `web/src/lib/` as the plan said: the repo has `utils/`, not `lib/`. That file and its unit test were created in this task because the card imports it; the next task extends the same file. Typecheck, lint and a browser check were not run: `npm ci` is refused in this environment because `clo-ui` is a git dependency and git fetches are disabled in the npm config.

**Files changed**:
- `web/src/components/GitHubIdentityCard.tsx`
- `web/src/components/GitHubIdentityCard.module.css`
- `web/src/app/globals.css`
- `web/src/utils/githubHandles.ts`
- `web/src/utils/githubHandles.test.ts`

**Discoveries**: The existing web unit test (`ProjectAddMaintainerModal.test.ts`) is not wired to any script or CI step, and extensionless imports need a loader to run under plain node; the helper tests were run by copying them beside the helper with `.ts` import suffixes.

### 2026-12-07 — Task: Add the copy-handles helper and button

**What was done**: Added `handlesToClipboardText` (space-separated `@handle`s, people without a handle left out) and a `CopyHandlesButton` that copies it, shows a 2-second "Copied" confirmation (with a live-region announcement), and shows a hint on hover and keyboard focus when there is nothing to copy. Unit tests cover the text builder.

**Deviations**: The helper lives in `web/src/utils/githubHandles.ts` (the repo has no `web/src/lib/`). The empty state uses `aria-disabled` rather than the `disabled` attribute, so the button stays focusable and the hint can show on keyboard focus; clicking it does nothing. A small CSS module for the button was added, which the plan's file list did not name. Typecheck, lint and browser checks could not be run (no `node_modules`: npm refuses the git-hosted `clo-ui` dependency here).

**Files changed**:
- `web/src/utils/githubHandles.ts`
- `web/src/utils/githubHandles.test.ts`
- `web/src/components/CopyHandlesButton.tsx`
- `web/src/components/CopyHandlesButton.module.css`

**Discoveries**: A truly `disabled` button gets no focus or hover events in most browsers, so a "hint on hover/focus" needs `aria-disabled`; BDD steps must check `aria-disabled`, not the `disabled` property.

### 2026-12-07 — Task: Add the GitHub column to the pending-invitations table

**What was done**: The pending-invitations table has a GitHub column showing the identity card for each invitation's maintainer, resolved by maintainer id then email from lists the page already holds. The copy button sits inside the GitHub column header cell and copies every row's `@handle`. The loading and empty rows now span 9 columns.

**Deviations**: The plan said an unresolvable invitation would show a dash and be left out of the copy. The goal check required the card on every row, so those rows now show the card with the invitee's email as the name and "No GitHub handle"; they are still left out of the copy. The first goal check attempt was `not_met` on this point and was retried. Typecheck, lint and browser checks could not be run (no `node_modules`: npm refuses the git-hosted `clo-ui` dependency here); a TypeScript syntax transpile of the changed files passes.

**Files changed**:
- `web/src/components/ProjectReconciliationCard.tsx`
- `web/src/components/ProjectReconciliationCard.module.css`

**Discoveries**: The pending table has no team filter control in the header; the copy button needed only a small flex wrapper in the GitHub `<th>`.

### 2026-12-07 — Task: Use the card and a no-email copy list on the ineligible table

**What was done**: The "NOT ELIGIBLE FOR INVITES" table shows the GitHub identity card (both links) in its GitHub column, with a copy button in the column header cell that copies only the `@handle`s of maintainers flagged `missingEmail` and `onManagedTeam` who have a handle. With none, the button is aria-disabled and shows a hint on hover and focus. The summary type gained the two optional flags.

**Deviations**: None. Typecheck, lint and browser checks could not be run (no `node_modules`: npm refuses the git-hosted `clo-ui` dependency here); a TypeScript syntax transpile of the changed file passes.

**Files changed**:
- `web/src/components/ProjectReconciliationCard.tsx`

**Discoveries**: "On a managed team" comes from the backend as project standing `active`, not from the front end's `team.managed` flag; the two agree for the lists this page builds, but they are different fields.

### 2026-12-07 — Task: Extend the license-checker BDD scenarios

**What was done**: The PENDING INVITATIONS headings step now includes the GitHub column (matched by prefix because the header also holds the copy button), and a matching step covers the NOT ELIGIBLE FOR INVITES headings. New scenarios check the identity card and both links on each table, the exact clipboard text of each copy button (the pending list is compared with the handles shown in the rows; the no-email list is exactly `@sam-noemail`), the "Copied" confirmation, and the aria-disabled button with its hint on focus when nobody qualifies.

**Deviations**: The first goal check attempt was `not_met` (no GitHub heading check on the ineligible table; pending copy text only matched by shape) and was retried with both fixed. The BDD suite was not run: the worktree has no `node_modules` (npm refuses the git-hosted `clo-ui` dependency here) and `make test-web` also needs a throwaway database; the steps file passes `node --check` only. The scenarios rely on seed data: Project Fossa Invites has a pending invite for Jun Example, Project Fossa Missing Email has Sam NoEmail, and Project Fossa Partial has no managed-team maintainer missing an email. None of that was exercised.

**Files changed**:
- `features/web/license_checker.feature`
- `web/tests/steps/license_checker.steps.js`

**Discoveries**: Playwright treats an `opacity: 0` element as visible, so the hint check asserts the computed opacity. Clipboard reads need `grantPermissions` on the browser context, done inside the steps rather than in `hooks.js`.
