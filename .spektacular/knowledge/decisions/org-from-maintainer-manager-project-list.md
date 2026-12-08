---
tags: [dot-project, maintainers, onboarding]
---

# A project's GitHub org comes only from the maintainer-manager project list

The Add Project table finds each onboarding issue's `.project` repo under the org
that CNCF staff record for the project in `maintainers/projects.csv` in
`cncf/maintainer-manager` (matched on the `project` column, taking `github_org`).
The API reads the file at runtime and keeps it for six hours; a failed read is not
kept, so the next page load tries again.

**Why not the sandbox application's org:** projects move to a new neutral GitHub
org during onboarding, so the org in the application is usually not where the
`.project` repo ends up. On 2026-12-08 four ready projects (OpenRL, OpenShell, K2s,
KubeRay) had a `.project` repo with a maintainers.yaml under `openrl-dev`,
`ai-openshell`, `k2s-project` and `kuberay-project`, which are exactly the orgs in
the list, while their applications named other orgs.

**Deliberately absent:** there is no fallback to the application's org, no GitHub
search, and no way for staff to type an org. If a project is not in the list, the
row says so and it waits until CNCF staff add it (agentregistry was in that state).
A listed org with no `.project` repo, or no maintainers.yaml, also waits.

**Name matching:** whitespace and case are ignored, hyphens count, and a row with a
blank org counts as not listed.
