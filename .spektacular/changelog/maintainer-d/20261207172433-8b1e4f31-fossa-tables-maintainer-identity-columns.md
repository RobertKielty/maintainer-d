---
created_date: "2026-12-07"
document_status: draft
project: maintainer-d
spec: 20261207172433-8b1e4f31-fossa-tables-maintainer-identity-columns
plan: 20261207172433-8b1e4f31-fossa-tables-maintainer-identity-columns
---

The FOSSA tables on a project page now look and read the same. Every table starts with a Maintainer Identity Card linking to the maintainer record and to their GitHub profile, team and invitation columns are clearer, and each ineligible maintainer shows the reason. Staff can re-run the LFX sync from a no-email row.

> Derived from project maintainer-d (this repo), spec/plan 20261207172433-8b1e4f31-fossa-tables-maintainer-identity-columns. See the project-level record for the full feature.

## What changed in this repo
- Renamed `GitHubIdentityCard` to `MaintainerIdentityCard` with name and @handle links.
- `ProjectReconciliationCard.tsx`: new headings and columns on all four FOSSA tables, team labels, 48 hour re-send time, ineligibility reasons, staff-only Re-check button.
- New `teamStandings.ts` and `ineligibility.ts` helpers with unit tests.
- `features/web/license_checker.feature` and its steps updated and extended.

## Why
Staff needed one consistent view of who is on which team, who has been invited and why someone cannot be, without back-end changes.
