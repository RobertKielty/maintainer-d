### Milestone 1: The ineligible list knows who is missing an email on a managed team
**What changes**: The backend marks each ineligible maintainer with whether their email is missing and whether they are on a managed team. Nothing is visible to staff yet; this is its own milestone because the no-email copy list depends on it and it can be tested and shipped without any screen change.
**Validation point**: Go tests show the two flags are right for managed/no-email, managed/with-email, and unmanaged maintainers, and existing eligibility tests still pass.

### Milestone 2: GitHub identity card and copy button
**What changes**: Staff see a reusable GitHub card (photo, real name, `@handle` linking to their maintainer-d record, a small GitHub icon linking to their GitHub page, initials when there is no photo) and a copy button that copies handles space-separated with a "copied" confirmation, or is disabled with a hint when there is nothing to copy. They are used on the two FOSSA tables in the next milestone.
**Validation point**: Unit tests prove the copied text; the card and button look right in light and dark themes.

### Milestone 3: FOSSA tables show the card and offer the two copy lists
**What changes**: The pending-invitations table gains a GitHub column with the copy button in its header cell, copying every row's handles, and the "NOT ELIGIBLE FOR INVITES" table shows the same card with a button that copies only managed-team maintainers with no email. Staff can paste each list into the onboarding issue comment by hand.
**Validation point**: BDD scenarios pass for both tables, including the disabled empty state, and a manual paste into a GitHub comment resolves the mentions.
