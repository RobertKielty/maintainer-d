### Milestone 1: The ineligible list knows who is missing an email on a managed team

#### - [ ] Task: Flag missing-email and managed-team on ineligible maintainers
**Id:** 0c626525-05ee-4adf-ac06-d1724ab96d22
**Repo:** maintainer-d
**Depends on:** none
**Execution:** agent

The classifier that already explains why a maintainer is ineligible also records two facts per maintainer: whether their email is missing and whether they are on a managed team. The web app then never has to read reason text. Existing eligibility behaviour is unchanged.

*Technical detail:* [context.md#task-flag-missing-email-and-managed-team-on-ineligible-maintainers](./context.md#task-flag-missing-email-and-managed-team-on-ineligible-maintainers)

**Acceptance criteria**:
- [ ] A managed-team maintainer with no email is reported as missing an email and on a managed team.
- [ ] A maintainer with an email, or not on a managed team, is not reported as both.
- [ ] Existing ineligibility reasons and eligibility results are unchanged.

### Milestone 2: GitHub identity card and copy button

#### - [ ] Task: Add the GitHub identity card
**Id:** 89cb70e9-bb00-4655-acd2-7df9a7bd9b65
**Repo:** maintainer-d
**Depends on:** none
**Execution:** agent

A reusable card shows a person by photo, real name and `@handle`, with the handle linking to their maintainer-d record and a separate small GitHub icon linking to their GitHub page. Initials are shown when there is no photo. Colours come from theme variables so it works in light and dark.

*Technical detail:* [context.md#task-add-the-github-identity-card](./context.md#task-add-the-github-identity-card)

**Acceptance criteria**:
- [ ] The card shows photo, name and @handle; the handle opens their maintainer-d record.
- [ ] A small GitHub icon next to it opens their GitHub page, as a separate link.
- [ ] Both links have accessible names.
- [ ] With no handle or a failed photo, initials are shown instead.
- [ ] The card is legible in light and dark themes.

#### - [ ] Task: Add the copy-handles helper and button
**Id:** bb45830d-12b0-4350-83bc-5d8569533351
**Repo:** maintainer-d
**Depends on:** none
**Execution:** agent

A pure helper builds the space-separated `@handle` text, leaving out people without a handle. A small button copies that text, briefly confirms it was copied, and is disabled with a hint when there is nothing to copy.

*Technical detail:* [context.md#task-add-the-copy-handles-helper-and-button](./context.md#task-add-the-copy-handles-helper-and-button)

**Acceptance criteria**:
- [ ] The copied text contains only @handles separated by single spaces.
- [ ] People without a handle are left out.
- [ ] An empty list disables the button and shows a hint on hover and keyboard focus.
- [ ] A "copied" confirmation appears after copying.

### Milestone 3: FOSSA tables show the card and offer the two copy lists

#### - [ ] Task: Add the GitHub column to the pending-invitations table
**Id:** e85fdbf4-4719-4f9b-bce4-305d0130aabd
**Repo:** maintainer-d
**Depends on:**
- 89cb70e9-bb00-4655-acd2-7df9a7bd9b65 — Add the GitHub identity card
- bb45830d-12b0-4350-83bc-5d8569533351 — Add the copy-handles helper and button
**Execution:** agent

The pending-invitations table gains a GitHub column showing the card for each invitation's maintainer, with the copy button inside the GitHub column header cell itself, not beside the table's filter controls, copying every row's handles. Invitations with no resolvable maintainer show a dash and are left out of the copy.

*Technical detail:* [context.md#task-add-the-github-column-to-the-pending-invitations-table](./context.md#task-add-the-github-column-to-the-pending-invitations-table)

**Acceptance criteria**:
- [ ] Every pending invitation row shows the GitHub card.
- [ ] The copy button is in the GitHub column header cell.
- [ ] One click on the column button copies every row's @handle, space-separated, and nothing else.
- [ ] The table's empty row still spans all columns.

#### - [ ] Task: Use the card and a no-email copy list on the ineligible table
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
- [ ] The table shows the card with both links (maintainer-d record and GitHub page).
- [ ] The copy button is in the GitHub column header cell.
- [ ] The button copies only managed-team, no-email maintainers who have a handle.
- [ ] When there are none, the button is disabled with a hint.

#### - [ ] Task: Extend the license-checker BDD scenarios
**Id:** 6f0eae73-ab98-4e84-8da3-7d78a897edbf
**Repo:** maintainer-d
**Depends on:**
- e85fdbf4-4719-4f9b-bce4-305d0130aabd — Add the GitHub column to the pending-invitations table
- 4e53e29a-dd73-4a8a-b9d8-08e4c0753ea8 — Use the card and a no-email copy list on the ineligible table
**Execution:** agent

The FOSSA license-checker feature and its steps cover the new column, both buttons, the exact copied text and the disabled empty state.

*Technical detail:* [context.md#task-extend-the-license-checker-bdd-scenarios](./context.md#task-extend-the-license-checker-bdd-scenarios)

**Acceptance criteria**:
- [ ] Scenarios check the new column heading and the card on both tables.
- [ ] Scenarios check the exact text copied by each button.
- [ ] A scenario checks the disabled button when no handles qualify.
