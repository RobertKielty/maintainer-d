---
tags: [project-teams, dot-project, data-quality, fossa]
---

# The FOSSA tables assume every maintainer is on a named team; monitoring the upstream syntax is deferred

Decision by the user, 2026-12-07, while planning the FOSSA tables consistency work: the web UI may assume every maintainer is on at least one named team, which is managed by default and unmanaged only when the project's maintainers YAML says `managed: false`. A team name on a person therefore always resolves to a team in the project's team list.

**Known counter-evidence, and why it is accepted.** The legacy migration left maintainers on no team (see `decisions/project-teams-standing-from-project-file.md`: 434 had an Active legacy link and ended with no team). The user's rule: for a project that has adopted `.project`, being on a team in the maintainers YAML is the gate, and anyone not on a team is not a maintainer; those people are destined to be removed from maintainer-d. The only legacy exceptions are a few projects that have not adopted `.project` yet (Kubernetes and Istio are named, plus a few others). The UI lists every team on a person and writes `(managed: false)` after a team the YAML explicitly marks not managed (managed teams are unmarked, since managed is the default); a person on no team at all gets nothing special.

**Deferred, and to be reminded of.** Being strict about monitoring the `cncf/automation` repo that defines the syntax of the maintainers YAML in a `.project` repo, and using its upstream syntax checker in maintainer-d, is later work. Remind the user when team data quality or `.project` parsing comes up.
