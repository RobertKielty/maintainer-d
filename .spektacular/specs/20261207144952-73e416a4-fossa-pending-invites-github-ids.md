---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# Feature: 20261207144952-73e416a4-fossa-pending-invites-github-ids

## Overview

After sending FOSSA invitations to a project's maintainers, staff need to tell those maintainers, in a comment on the project's sandbox onboarding issue, that their invitations are on the way. This makes that comment quick to prepare. The pending-invitations table shows who each invitation is for, with their GitHub photo, name and handle, and a button copies everyone's `@handle` as one list to paste into the comment. A second button does the same for managed-team maintainers whose email could not be found, so staff can ask them to add it to their LFX profile and not miss out on CNCF services. Posting the comment stays a manual step.

## Requirements

- [x] **Who each invitation is for.**
  The pending-invitations table has a GitHub column showing, for each invitation, the maintainer's photo, real name and `@handle`, linking to that maintainer's page.
- [x] **Copy the invited list.**
  A button at the top of that column copies every row's `@handle` as one space-separated list, and nothing else (no names, emails or other text). It confirms that the copy happened. A row whose maintainer has no GitHub handle is left out.
- [x] **Who has no email.**
  The "Maintainers ineligible for invitation" table shows the same photo, name and `@handle` for each maintainer, with the handle linking to that maintainer's page.
- [x] **Copy the no-email list.**
  A button at the top of that table's GitHub column copies, as a space-separated list of `@handle`s, only maintainers who are on a managed team and whose record has no email, even after an LFX sync. Maintainers ineligible for any other reason, and maintainers with no GitHub handle, are left out.
- [x] **Consistent identity display.**
  A maintainer's photo, name and handle look and behave the same wherever they are shown, and the photo falls back to the person's initials when GitHub has none.

## Constraints

- Nothing is posted to the onboarding issue by the application; commenting stays a manual step.
- The new elements must work in both light and dark themes.
- The meaning of "eligible for invitation", FOSSA invitations and the FOSSA poller must not change.
- The buttons and card appear only on the two existing tables, and use data the application already holds (handle, name, managed-team membership, email); nothing new is stored.

## Acceptance Criteria

- [x] **Column shown.**
  With open invitations on a project, the pending-invitations table shows a GitHub column with each person's photo, name and `@handle`, and the handle links to that maintainer's page.
- [x] **Invited list copy.**
  Clicking the button at the top of that column and then pasting yields `@alice @bob @carol`: one `@handle` per row, in table order, and nothing else. The page shows that the copy happened.
- [x] **Matches the table.**
  The copied list always reflects what the table currently shows, for example after an invitation is removed or the page is refreshed.
- [x] **Ineligible table display.**
  The "Maintainers ineligible for invitation" table shows each person's photo, name and `@handle`, and the handle links to that maintainer's page.
- [x] **No-email list copy.**
  Clicking the button on the ineligible table and pasting yields only the handles of managed-team maintainers whose reason is a missing email. A maintainer ineligible because they are not on a managed team does not appear, and neither does a maintainer who has an email.
- [x] **Empty case.**
  When a list has nobody in it, its button is disabled, and a hint saying there is nobody to copy shows on hover or focus.
- [x] **No photo case.**
  A person without a GitHub photo shows their initials in place of the photo.
- [x] **Themes.**
  The card, the buttons and their confirmation and hint messages are legible in both light and dark themes.
- [x] **Nothing posted.**
  Using either button leaves the onboarding issue unchanged.

## Technical Approach

- Build the card as one reusable component from the existing handle link and the photo handling already used on the maintainer page, so other pages can adopt it.
- Derive each copied list from the same row data the table renders.

## Success Metrics

- Staff can produce the invited-maintainers list and the no-email list for an onboarding comment in one click each, with no hand-typed handles.

## Non-Goals

- Posting or editing the onboarding issue automatically.
