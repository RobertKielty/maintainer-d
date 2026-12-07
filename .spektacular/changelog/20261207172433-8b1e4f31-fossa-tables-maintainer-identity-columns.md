---
created_date: "2026-12-07"
document_status: final
closed_date: "2026-12-07"
---

# FOSSA tables: Maintainer Identity Card and consistent columns

## What was built
The four FOSSA tables on the project page (CNCF FOSSA TEAM, FOSSA INVITATIONS SENT AND PENDING, the eligible table, NOT ELIGIBLE) now share one layout. Front-end only; no back-end change.
- The GitHub identity card is renamed the Maintainer Identity Card and is the first column (MAINTAINER) of every table. The name links to the maintainer-d record; the @GitHub ID links to GitHub in a new tab. A person with no record shows plain name and handle with a "not in maintainer-d" note.
- Team columns: the FOSSA team and NOT ELIGIBLE tables list every team with "(managed: false)" after teams that are not managed; the invitations and eligible tables list managed teams only.
- The FOSSA team table loses its Match column and gains FOSSA EMAIL and FOSSA ROLE headings.
- The invitations table gains SENT INVITE TO, SENT ON, STATUS, RE-SENT IF NOT ACCEPTED BY (48 hours after sending, matching the poller), LAST CHECKED and ERROR columns, and the copy-handles button moves into the MAINTAINER heading.
- NOT ELIGIBLE gives a reason per person. A missing email says "No email found for this maintainer. Last LFX sync <time>." or that no sync has been run. Staff see a Re-check button (runs the LFX sync) when the last sync is more than 10 minutes old or never ran.
- Helpers `teamStandings.ts` and `ineligibility.ts` with unit tests; BDD scenarios and steps updated and extended.

## Why
The tables showed the same people in different shapes, so staff could not scan them or copy handles consistently. For projects that adopted .project, being on a team in the maintainers file is the gate; showing team standing and the reason for ineligibility lets staff fix gaps (for example a missing email) without leaving the page.

## Deviations from the plan
- The Match column removal and "(managed: false)" display were refined with the user during planning and recorded as spec amendments.
- The BDD suite, web lint and typecheck could not be run in the worktree (no node_modules); checks were a syntax transpile, scratch-copy unit tests (16 pass) and reviewer reads. Running `make ci-local` with a throwaway database is the first item of the test plan.
- The role sort in the FOSSA team table was a pre-existing self-comparison; it now uses a shared role lookup.
- The non-staff re-check scenario signs in as antonio-example and is unverified against the Missing Email project.
- The "ELIGABLE" typo in the eligible table title was left unchanged.
