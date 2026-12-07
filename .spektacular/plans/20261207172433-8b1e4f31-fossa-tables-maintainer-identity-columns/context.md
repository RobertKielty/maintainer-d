---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Context: 20261207172433-8b1e4f31-fossa-tables-maintainer-identity-columns

## Current State Analysis

The FOSSA section lives in `web/src/components/ProjectReconciliationCard.tsx`. Today the CNCF FOSSA TEAM table has separate name, GitHub, PROJECT TEAM, email, role and match columns (~:1461); the eligible table, the PENDING INVITATIONS table (expiry computed at 72h, ~:1798, while the poller re-sends at 48h) and the NOT ELIGIBLE FOR INVITES table (~:1862) each use their own column sets; the card from the previous spec (`GitHubIdentityCard`) links name→GitHub icon and @handle→maintainer record. The page already receives per-team managed flags (`teams`), `missingEmail`/`onManagedTeam` on ineligible rows, `lfxLastSyncAt`/`lfxLastSyncStatus`, staff-only `canEdit` and `onRunLfxSync` (which polls the run and refreshes the page). No back-end change is needed.

## Per-Task Technical Notes

### Task: Rename the card to Maintainer Identity Card and flip its links
- `web/src/components/GitHubIdentityCard.tsx` and `.module.css` — rename (git mv) to `MaintainerIdentityCard`; name becomes `<Link href=/maintainers/<id>>` when `maintainerId` set; `@handle` becomes `<a href=https://github.com/<handle> target=_blank rel="noopener noreferrer">`; drop the icon link; add `notInMaintainerD` prop → plain name + small note; keep `data-testid` (rename to `maintainer-identity-card`).
- `web/src/components/ProjectReconciliationCard.tsx:~12,1810,1890` — update the import and usages (only the rename; layout is in later tasks).
- `web/src/app/globals.css` — add theme-aware variable for the note colour only if existing `--md-*` muted text variable is not enough.
- `web/tests/steps/license_checker.steps.js`, `features/web/license_checker.feature` — selectors using `github-identity-card` are updated in the BDD task.
- **Complexity**: Low. **Token estimate**: ~25k. **Agent strategy**: single agent, sequential.

### Task: Add the team, reason, re-check and re-send helpers with unit tests
- `web/src/utils/teamStandings.ts` (new) — `teamStandings`, `managedTeamNames`, `standingLabel`.
- `web/src/utils/ineligibility.ts` (new) — `ineligibilityReason` (precedence from `cmd/web-bff/main.go:6731-6768` flags) and `canOfferRecheck` (10-minute threshold constant), `resendTime` (48h, matches `fossaInviteTTL` in `cmd/fossa-poller/main.go`).
- `web/src/utils/teamStandings.test.ts`, `web/src/utils/ineligibility.test.ts` (new) — node:test following `web/src/utils/githubHandles.test.ts`; run via scratch copy with `.ts` import suffix since extensionless imports do not run under plain node.
- No-email wording: "No email found for this maintainer. Last LFX sync <time>." / "…No LFX sync has been run for this project." Never "LFX has no email".
- **Complexity**: Medium. **Token estimate**: ~30k. **Agent strategy**: 2 parallel agents (teams helper, reason/rule helpers) then integrate.

### Task: Re-column the CNCF FOSSA TEAM table
- `web/src/components/ProjectReconciliationCard.tsx:~1461-1565` — headings MAINTAINER (sort "name"), CNCF PROJECT TEAM, FOSSA EMAIL (sort "email"), FOSSA ROLE (sort "role"); remove GitHub and "Maintainerd Match" columns; MAINTAINER cell = card (`notInMaintainerD` when `member.id` is 0/absent; name fallback to github); team cell = all team names via helpers, each team that is not managed followed by `(managed: false)`; unmatched rows have no team lookup.
- `web/src/components/ProjectReconciliationCard.module.css` — small style for the "not in maintainer-d" note if not in the card module.
- **Complexity**: Low. **Token estimate**: ~20k. **Agent strategy**: single agent.

### Task: Re-column the FOSSA invitations sent and pending table
- `web/src/components/ProjectReconciliationCard.tsx:~1723-1830` — title to FOSSA INVITATIONS SENT AND PENDING; headings MAINTAINER (with `CopyHandlesButton`, test id `copy-pending-invite-handles`), CNCF PROJECT TEAM (managed teams only, via `managedTeamNames`; `inviteProjectTeams` at ~:778 returns managed team names), SENT INVITE TO, SENT ON, STATUS, RE-SENT IF NOT ACCEPTED BY (use `resendTime`, replacing `72 * 60 * 60 * 1000` at ~:1798), LAST CHECKED, ERROR (Remove retained); drop the FOSSA TEAM column; `colSpan` 8; keep `inviteStatusLabel` (:595) and `pendingInvites` filter (:606) unchanged. Fallback name = invite email.
- `web/tests/steps/license_checker.steps.js` — covered by the BDD task.
- **Complexity**: Medium. **Token estimate**: ~25k. **Agent strategy**: single agent.

### Task: Re-column the eligible and not-eligible tables with the new reasons
- `web/src/components/ProjectReconciliationCard.tsx:~1573-1690` (eligible table) — after the checkbox: MAINTAINER (card), CNCF PROJECT TEAM (managed teams only, via `managedTeamNames`), CNCF REGISTERED EMAIL, INVITATION PENDING, SENT ON, LAST CHECKED, ERROR; title unchanged (keep "ELIGABLE"); the team filter and selection logic untouched.
- `web/src/components/ProjectReconciliationCard.tsx:~1862-1910` (not-eligible) — MAINTAINER (card + `CopyHandlesButton` testid `copy-no-email-handles`, uses `noEmailHandlesText` at ~:797), PROJECT TEAM (`standingLabel` for each of the person's teams, joined by ", "), REASON FOR INELIGIBILITY (`ineligibilityReason` with `lfxLastSyncAt` and `formatDateTime`); remove the separate email column (the CNCF registered email no longer shown on this table, per the user's column list).
- `web/src/components/ProjectReconciliationCard.module.css` — reason block style if needed.
- **Complexity**: Medium. **Token estimate**: ~35k. **Agent strategy**: 2 parallel agents (eligible table, not-eligible table), sequential integration.

### Task: Add the re-check button to the no-email reason
- `web/src/components/ProjectReconciliationCard.tsx:~1985-2030` — lift the sync click handler into one `runLfxSync` callback (uses `onRunLfxSync`, `lfxSyncRunning`, `lfxSyncError` state already in the component), used by the header button and the new row button; render the row button when `canOfferRecheck({isStaff: canEdit && !!onRunLfxSync, syncRunning: lfxSyncRunning, lastSyncAt: lfxLastSyncAt, now})` and the reason is the no-email one. Evaluate `now` with a state tick or on render so the button appears when the threshold passes without a reload (a simple re-render on focus is acceptable).
- `web/src/app/projects/[id]/ProjectRouteClient.tsx:~572-605` — no change (handler already polls and refreshes).
- `web/src/components/ProjectReconciliationCard.module.css` — button style reusing `transitionButton`/`refreshButton` look with theme variables.
- **Complexity**: Medium. **Token estimate**: ~20k. **Agent strategy**: single agent.

### Task: Update and extend the web BDD scenarios
- `features/web/license_checker.feature` — update heading tables (CNCF FOSSA TEAM, FOSSA INVITATIONS SENT AND PENDING, eligible, NOT ELIGIBLE), card-link scenarios, copy-button scenarios (header text now "MAINTAINER" with button), add scenarios for managed team column, not-eligible team list on Project Fossa Partial ("maintainers, emeritus (managed: false)" — Quinn Former), reasons (Sam NoEmail on Fossa Missing Email), unmatched member note, 48-hour re-send, re-check button for staff/non-staff.
- `web/tests/steps/license_checker.steps.js` — update `identityCell`, heading steps, `copyButton`; new steps for the re-check button and the notes.
- Last-sync staleness: seed state decides; if the seed has no sync audit row the "never run" case is natural and the "recent sync" case needs a fixture hook — use an existing test hook if one exists, otherwise cover via unit tests and flag to the user (no seed/back-end change without approval).
- Run with a throwaway database DSN (`make test-web` drops the schema of MD_DB_DSN); `make ci-local` handles this.
- **Complexity**: High. **Token estimate**: ~50k. **Agent strategy**: parallel analysis of steps, sequential integration.


## Testing Strategy

- Helper unit tests (node:test) beside the helpers: team labels, reason precedence and wording, re-check rule incl. the exact 10-minute boundary, 48h re-send time.
- BDD in `features/web/license_checker.feature` with steps in `web/tests/steps/license_checker.steps.js`, run with a throwaway DSN via `make ci-local` / `make test-web`.
- Manual (captured in the implementation test plan): light/dark appearance; pasting the copy lists into a GitHub comment preview; re-check click-through if the BDD cannot run a sync.

## Project References

- Spec `20261207172433-8b1e4f31-fossa-tables-maintainer-identity-columns` (this plan's spec).
- Predecessor spec `20261207144952-73e416a4-fossa-pending-invites-github-ids` (card, copy buttons, flags) and `20261207124832-23631190-project-scoped-lfx-sync` (last-sync time, sync action).
- Repo: maintainer-d, root `/home/rk/cncf/gh/maintainer-d`. Every requirement lands in `web/` of this repo.
- Knowledge: no always-applied entries; AGENTS.md Web UI Theme Rule and commit-message rules.

## Token Management Strategy

| Tier | Token Budget | Agent Strategy |
|------|-------------|----------------|
| Low | ~10k | Single agent, sequential |
| Medium | ~25k | 2-3 parallel agents |
| High | ~50k+ | Parallel analysis, sequential integration |

## Migration Notes

None. No data or API change.

## Performance Considerations

None of note: the helpers run over lists already held on the page.
