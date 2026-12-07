---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# FOSSA pending invitations: GitHub identities and copy lists

## What was built

The FOSSA section of a project page now shows who each invitation went to by GitHub identity, and lets staff copy @handle lists for the onboarding issue comment.

- A reusable GitHub identity card: photo (initials when there is none), real name, the `@handle` linking to the maintainer's maintainer-d record, and a separate small GitHub icon linking to their GitHub profile.
- The PENDING INVITATIONS table has a GitHub column with the card on every row. A copy button in that column's header copies every row's `@handle`, space-separated and nothing else, and shows "Copied" for two seconds.
- The NOT ELIGIBLE FOR INVITES table shows the same card, and its header button copies only the handles of maintainers on a managed team whose record still has no email (after LFX sync) and who have a handle. With none, the button is disabled and shows a hint on hover and keyboard focus.
- The web-bff ineligible-maintainer summary gained `missingEmail` and `onManagedTeam` booleans so the web app does not parse reason text.
- BDD scenarios cover the new column, the card and its links, the exact clipboard text of both buttons and the disabled state.

Nothing is posted to the onboarding issue automatically, and eligibility, invitations and the poller are unchanged.

## What it enables

After sending invitations, staff can paste one list into the onboarding issue to tell invitees their invites were sent, and another to tell the maintainers whose LFX profile has no email that none was found, without typing handles by hand.

## Deviations from the plan

- Helpers are in `web/src/utils/` because the repo has no `web/src/lib/`.
- Pending invitations that cannot be matched to a maintainer show the card with the invitee's email and "No GitHub handle" instead of a dash (a goal check required a card on every row); they are left out of the copy.
- The empty-state button uses `aria-disabled` so it stays focusable and the hint can show on keyboard focus.
- Typecheck, lint and the BDD suite were not run: the web dependencies could not be installed in the build worktree because npm refuses the git-hosted `clo-ui` dependency there. Go tests, the helper's unit tests, a syntax check of the steps and a TypeScript syntax transpile of the components were run.
