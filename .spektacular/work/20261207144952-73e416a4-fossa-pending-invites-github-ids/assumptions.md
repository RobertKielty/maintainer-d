### Structured flags for the no-email list (discovery)
- **Decision**: add `missingEmail` and `onManagedTeam` booleans to the ineligible summary and have the copy button filter on them.
- **Rationale**: the classifier already knows both facts; avoids parsing the display `reason` text.
- **Rejected**: matching "Missing email" in `reason`; adding a separate endpoint.

### Handle lookup stays in the browser (discovery)
- **Decision**: resolve an invite's maintainer from data the page already holds.
- **Rationale**: same pattern as the existing project-team lookup; no API change.
- **Rejected**: extending the invites API response with handle and name.

### Chosen direction (architecture)
- **Decision**: shared identity-card component + pure copy-text helper in the web app; two booleans added to the ineligible summary in the BFF; no API change for invites.
- **Rationale**: smallest change that satisfies the spec; evidence in research.md.
- **Rejected**: parsing the reason text; backend-resolved invite payload; reusing the old handle link unchanged.

### Conventions source (architecture)
- **Decision**: with no knowledge-base conventions recorded, list the applicable AGENTS.md rules as the conventions.
- **Rationale**: they are the repo's recorded standards and bear directly on this work.
- **Rejected**: writing "none apply" (would hide the theme rule).

### New card does not replace the old handle link globally (components)
- **Decision**: add a new card; leave `GitHubHandle` and its one caller alone.
- **Rationale**: avoids an unrelated refactor (AGENTS.md: keep changes minimal).
- **Rejected**: rewriting `GitHubHandle` into the card (would change the file viewer's look).

### Booleans, not a reason enum (data_structures)
- **Decision**: two booleans on the ineligible summary.
- **Rationale**: a person can have several reasons; the copy rule needs exactly two facts.
- **Rejected**: reason enum (needs list handling), parsing reason text (brittle).

### Two links on the card, button in the column header (user feedback at walkthrough)
- **Decision**: handle links to the maintainer-d record; a small GitHub icon links to the GitHub profile; the copy button lives inside the GitHub column header cell.
- **Rationale**: user request; both links are useful to staff.
- **Rejected**: placing the button beside the table's filter controls.
