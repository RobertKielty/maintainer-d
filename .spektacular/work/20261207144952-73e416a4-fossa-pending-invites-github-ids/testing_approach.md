Test types and what each guarantees:

- **Unit (front end, node:test).** The clipboard-text helper: `@handle` entries joined by single spaces, entries without a handle omitted, empty input gives empty text, nothing else is ever in the text. Also the initials fallback derivation.
- **Go tests (BFF).** The ineligible summary sets `missingEmail` and `onManagedTeam` correctly: a managed-team maintainer with no email gets both; one with an email, or not on a managed team, does not. Existing eligibility and reason tests stay green, which guards the "no change to eligibility, invitations or poller" requirement.
- **BDD (Cucumber + Playwright).** On the license-checker feature: the PENDING INVITATIONS table shows a GitHub column with photo, name, an `@handle` linking to the maintainer-d record and a GitHub icon linking to their GitHub page, with the copy button in the column header; its button copies every row's handles space-separated; the "NOT ELIGIBLE FOR INVITES" table shows the same card; its button, also in the column header, copies only managed-team, no-email maintainers with a handle; with none, the button is disabled and shows a hint. The existing heading-table step is updated for the new column.
- **Deliberate gaps.** No visual-regression tooling is added; light/dark appearance is checked by hand.

Success metric (staff produce both lists in one click each, with no hand-typed handles): covered by the BDD scenarios asserting the exact clipboard text after a single click on each button.

Manual reviews:
- **Manual — captured in the implementation test plan**: look at both tables and the identity card in light and dark themes (photo, initials fallback, button, hint, copied confirmation).
- **Manual — captured in the implementation test plan**: paste a copied list into a GitHub comment and confirm the @mentions resolve.
