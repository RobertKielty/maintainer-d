---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Test plan: FOSSA pending invitations GitHub IDs

## Success metric: staff produce the invited-maintainers list and the no-email list in one click each

Automated: the BDD scenarios in `features/web/license_checker.feature` assert the exact clipboard text after one click on each button. The manual review below covers what automation cannot: pasting into GitHub.

## Manual review 1: appearance in light and dark themes

- **What is checked**: the GitHub identity card (photo, name, `@handle`, GitHub icon, initials fallback), the copy buttons, the "Copied" confirmation and the empty-state hint.
- **Where**: a project page with FOSSA selected, SERVICES / LICENSE CHECKER section, the PENDING INVITATIONS table and the NOT ELIGIBLE FOR INVITES table. Use `scripts/run-local-web.sh` and sign in via `/auth/test-login?login=<github_username>`. In the local seed data, Project Fossa Invites has a pending invite, Project Fossa Missing Email lists a maintainer with no email, and Project Fossa Partial has nobody missing an email.
- **What to look for**: switch the theme toggle between light and dark on each table. Text and the GitHub icon are legible against the cell background, the photo ring is visible, the initials circle shows when a photo is blocked (for example with the network offline), the disabled button looks disabled, and the hint appears on hover and on keyboard focus without being clipped by the table.
- **Passes when**: nothing is unreadable or clipped in either theme, and the button sits inside the GitHub column header cell on both tables.
- **Who / when**: the maintainer-d developer, before merging.

## Manual review 2: pasted lists mention the right people

- **What is checked**: the copied text works in a real GitHub comment.
- **Where**: any scratch issue or the onboarding issue's comment box (preview only, do not post).
- **What to look for**: click the copy button on each table and paste. The pending list shows one `@handle` per pending invitee separated by single spaces; the no-email list shows only managed-team maintainers with no email who have a handle. In the preview each handle resolves to a mention.
- **Passes when**: every pasted handle resolves and no extra text or missing person appears.
- **Who / when**: the maintainer-d developer, before merging.
