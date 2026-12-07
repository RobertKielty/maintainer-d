---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Test Plan: FOSSA tables, maintainer identity columns

The behavioural scenarios live in `features/web/license_checker.feature`. They could not be run in the implementation worktree (no node_modules, browser or database), so the first item below is to run them. The remaining items are the manual reviews and the cases the seed data cannot show.

Setup for all items: start the local web app (`scripts/run-local-web.sh`), sign in at `http://127.0.0.1:8001/auth/test-login?login=staff-tester`, and open the project page of the seeded project with missing emails (the "Missing Email" project). Use a throwaway database, never the dev DSN, for the BDD run.

## 1. Run the BDD suite (pre-PR, the author)

- **What**: every scenario in `features/web/license_checker.feature` passes, including the new ones: FOSSA team table headings with no match column, eligible table headings, card first in every maintainer table, the no-email reason naming the last LFX sync, the re-check button shown to staff and hidden for a non-staff sign-in.
- **How**: run `make ci-local` (or `WEB_BDD_USE_MICROCKS=true make test-web`) with `MD_DB_DSN` pointing at a throwaway container database. `make test-web` drops the schema of whatever `MD_DB_DSN` names.
- **Pass**: zero failed scenarios; web lint and typecheck also pass.
- **Check inside the run**: the non-staff scenario signs in as `antonio-example`. Confirm that account can see the Missing Email project's tables. If it cannot, the "re-check hidden" scenario passes for the wrong reason; pick a maintainer account who can see them.

## 2. Light and dark appearance review (pre-merge, the author or a designer)

- **Where**: the Missing Email project page, all four FOSSA tables (CNCF FOSSA TEAM, FOSSA INVITATIONS SENT AND PENDING, the eligible table, NOT ELIGIBLE), in both themes (toggle with the theme control in the app shell).
- **Look for**: the Maintainer Identity Card (name link, @handle link, the "not in maintainer-d" note), the "(managed: false)" text, the no-email reason line, the copy buttons and the Re-check button.
- **Pass**: text is readable against its background in both themes; link colours are distinct from plain text; no element keeps a light-only colour in dark mode; the Re-check button matches the other invite action buttons in both themes.

## 3. Pasting the copy lists into a GitHub comment (the author)

- **Where**: the copy button in the MAINTAINER heading of the invitations table (`copy-pending-invite-handles`) and of the NOT ELIGIBLE table (`copy-no-email-handles`).
- **How**: click each button, open any GitHub issue, paste into a new comment, and use the Preview tab.
- **Pass**: each handle appears as an @mention (one per person, no duplicates, no stray characters); the preview shows no formatting errors. Do not submit the comment.

## 4. Re-check from the row (staff, pre-release)

- **What to measure**: staff can re-run the LFX sync from the NOT ELIGIBLE row, and the button appears only when it is useful.
- **How (shown)**: as staff, open a project with a person who has no email and whose last LFX sync is more than 10 minutes old (or never run). Expect the reason "No email found for this maintainer. Last LFX sync <time>." (or "No sync has been run from LFX for this project.") and a Re-check button.
- **How (click)**: click Re-check. Expect the same behaviour as the header LFX SYNC button: sync starts, the page polls, the tables refresh, and a failed sync shows its error in the row.
- **How (hidden)**: straight after a sync finishes, reload. Expect the button to be gone for the next 10 minutes. Leave the page open and confirm it reappears once 10 minutes have passed (the page checks every 30 seconds).
- **How (non-staff)**: sign in as a non-staff maintainer. Expect the reason text but no button.

## 5. Cases the seed data cannot show (the author, with a scratch project or a mocked payload)

- **A person on both a managed and an unmanaged team**: in the CNCF FOSSA TEAM and NOT ELIGIBLE tables the team list shows every team with "(managed: false)" after only the unmanaged one; in the invitations and eligible tables only the managed team is shown. Pass: all three statements hold.
- **A FOSSA team member who is not a maintainer**: the row shows the plain FOSSA email and role, with the card marked "not in maintainer-d" (plain name and handle, no links to a record). Pass: no broken link, no crash.
- **Unit coverage already in place**: `web/src/utils/teamStandings.test.ts` and `web/src/utils/ineligibility.test.ts` cover the team labels, reason precedence, the 10 minute threshold and the 48 hour re-send time. Run them with the web test command once node_modules is installed.

## 6. Re-send time (the author)

- **What**: the RE-SENT IF NOT ACCEPTED BY column shows 48 hours after the SENT ON time, matching the poller's `fossaInviteTTL`.
- **How**: compare the two columns for any pending invitation.
- **Pass**: the difference is exactly 48 hours.
