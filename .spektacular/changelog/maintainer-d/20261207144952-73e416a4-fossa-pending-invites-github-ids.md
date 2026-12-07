---
created_date: "2026-12-07"
document_status: draft
project: maintainer-d
spec: 20261207144952-73e416a4-fossa-pending-invites-github-ids
plan: 20261207144952-73e416a4-fossa-pending-invites-github-ids
---

Staff working on a project's FOSSA section now see each invitee's GitHub identity (photo, name, @handle, GitHub link) in both the pending invitations and not-eligible tables, with one-click buttons that copy @handle lists for pasting into the onboarding issue. Nothing is posted automatically.

> Derived from project maintainer-d (this repository), spec/plan 20261207144952-73e416a4-fossa-pending-invites-github-ids. See the project-level record for the full feature.

## What changed in this repo

- web-bff: the ineligible-maintainer summary carries `missingEmail` and `onManagedTeam`; tested with Postgres-free unit tests of the classifier.
- Web: new `GitHubIdentityCard` and `CopyHandlesButton` components, a handle helper module with unit tests, a theme-aware avatar-ring variable for light and dark, and the two FOSSA tables updated.
- BDD: new and updated scenarios and steps in the license-checker feature.

## Why

Staff need to tell invitees that invitations went out, and tell maintainers without an LFX email that none was found, without typing handles by hand.
