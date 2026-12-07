---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Context: 20261207144952-73e416a4-fossa-pending-invites-github-ids

## Current State Analysis

The pending-invitations table has no GitHub column; the ineligible table shows the handle as plain text. A handle-link component without photo exists, and avatar-with-initials code exists on the maintainer card. The BFF ineligible summary lacks structured flags for the two copy-list conditions. See research.md for line references.

## Per-Task Technical Notes

### Task: Flag missing-email and managed-team on ineligible maintainers

- `cmd/web-bff/main.go:722` — add `MissingEmail`/`OnManagedTeam` (json `missingEmail`, `onManagedTeam`) to `fossaInviteIneligibleSummary`.
- `cmd/web-bff/main.go:6722` — in `classifyIneligibleMaintainers`, set the flags where the missing-email reason and managed-team membership are already evaluated.
- `cmd/web-bff/fossa_invite_candidates_test.go:95` — extend the existing test with managed/no-email, managed/with-email and unmanaged cases.

**Complexity**: Low
**Token estimate**: ~15k tokens
**Agent strategy**: Single agent, sequential execution

### Task: Add the GitHub identity card

- `web/src/components/GitHubIdentityCard.tsx` (new) — photo via next/image from `https://github.com/<handle>.png` (host already allowed in `web/next.config.mjs:13`), name, `@handle` link to `/maintainers/<id>`, a separate small GitHub icon link (inline SVG using currentColor, `target="_blank"`, `rel="noopener noreferrer"`, accessible name) to `https://github.com/<handle>`, initials fallback (pattern at `web/src/components/MaintainerCard.tsx:81,334-350,478-490`).
- `web/src/components/GitHubIdentityCard.module.css` (new) — theme variables only.
- `web/src/app/globals.css` — add theme-aware variables for light and `data-theme` dark for photo ring and initials background.

**Complexity**: Medium
**Token estimate**: ~25k tokens
**Agent strategy**: Single agent, sequential execution

### Task: Add the copy-handles helper and button

- `web/src/lib/githubHandles.ts` (new) — `handlesToClipboardText`.
- `web/src/lib/githubHandles.test.ts` (new) — node:test unit tests, following the existing web unit test layout.
- `web/src/components/CopyHandlesButton.tsx` (new) and CSS module — `navigator.clipboard.writeText` (pattern at `web/src/app/companies/[id]/page.tsx:223`), timed "copied" state, `disabled` with `title`/`aria-describedby` hint for hover and focus, theme variables.

**Complexity**: Medium
**Token estimate**: ~25k tokens
**Agent strategy**: Single agent, sequential execution

### Task: Add the GitHub column to the pending-invitations table

- `web/src/components/ProjectReconciliationCard.tsx:1680-1770` — add GitHub header whose `<th>` contains the copy button (not placed beside the team filter control) and a cell with the card; update the empty-row `colSpan` (currently 8).
- `web/src/components/ProjectReconciliationCard.tsx:745-790` — extend the existing id/email lookup maps to give each invitation's maintainer name and handle.
- `web/src/components/ProjectReconciliationCard.module.css` — column width and header layout.

**Complexity**: Medium
**Token estimate**: ~30k tokens
**Agent strategy**: Single agent, sequential execution

### Task: Use the card and a no-email copy list on the ineligible table

- `web/src/components/ProjectReconciliationCard.tsx:1797-1835` — replace the GitHub cell with the card; button in the GitHub `<th>` copies entries where `missingEmail && onManagedTeam` and a handle exists.
- `web/src/components/ProjectReconciliationCard.tsx` — extend the ineligible-summary TypeScript type with the two flags.

**Complexity**: Low
**Token estimate**: ~20k tokens
**Agent strategy**: Single agent, sequential execution

### Task: Extend the license-checker BDD scenarios

- `features/web/license_checker.feature:84,183` — new scenarios for both tables.
- `web/tests/steps/license_checker.steps.js:201-232` — update the heading-table step for the new column; add steps for clipboard text (grant clipboard permission in Playwright) and the disabled state.
- Run `make test-web` only against a throwaway container DSN (never the env DSN).

**Complexity**: Medium
**Token estimate**: ~30k tokens
**Agent strategy**: Single agent, sequential execution

## Testing Strategy

- Go: extend the ineligible-classification test with managed/no-email, managed/with-email and unmanaged cases.
- Unit (node:test): clipboard-text helper and initials fallback.
- BDD: pending and ineligible tables, exact clipboard text, disabled empty state. Use a throwaway container DSN for make test-web, never the environment DSN.
- Manual: light and dark themes; paste into a GitHub comment.

## Project References

- Spec: 20261207144952-73e416a4-fossa-pending-invites-github-ids
- Repo root: /home/rk/cncf/gh/maintainer-d (registry name maintainer-d)
- Knowledge: decisions/project-teams-standing-from-project-file (managed-team standing from the .project file).
- AGENTS.md: Web UI Theme Rule.

## Token Management Strategy

| Tier | Token Budget | Agent Strategy |
|------|-------------|----------------|
| Low | ~10k | Single agent, sequential |
| Medium | ~25k | 2-3 parallel agents |
| High | ~50k+ | Parallel analysis, sequential integration |

## Migration Notes

None. No schema change.

## Performance Considerations

None of note: lookups are over lists the page already holds.
