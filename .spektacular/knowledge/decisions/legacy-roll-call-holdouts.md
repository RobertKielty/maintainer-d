---
tags: [dot-project, maintainers, migration]
---

# Legacy roll call is for .project holdouts, listed in the foundation CSV

Projects that have not adopted a `.project` repo (the "holdouts") are the only
projects that keep the legacy roll call section on the project page. The
foundation lists them in `project-maintainers.csv` in `github.com/cncf/foundation`
(on the `main` branch).

**Built:** the project page shows the legacy roll call only for projects in that
CSV. The API reads the file at runtime, reuses it for six hours, and fails open
(every project keeps the section) when it cannot be read and nothing is cached.
Every other project has no LEGACY ROLL CALL entry, and its old `/github` address
goes to the DOT-PROJECT ROLL CALL section. New projects are added with a
`.project` maintainers.yaml only, never a legacy maintainer file.

**Matching is by name, with explicit aliases.** The CSV's blocks are matched to
maintainer-d projects by name, and the `holdouts` package has an alias table for
the blocks named differently. A block with a maturity starts a project; a block
with a blank maturity is a further team of the project above it. Checked against
the production project list on 2026-12-08: Knative, Prometheus, Linkerd and TiKV
match by name, and the aliases map "Kubernetes steering" to "Kubernetes Steering
Committee", "Kubernetes maintainers" to "Kubernetes", and Linkerd's "Steering
Committee" to "Linkerd Steering Committee". That keeps the section on 7 of 281
projects. When the CSV gains or renames a block, add or fix its alias, and check
that every block still matches one production project.

**Deferred:** using the CSV's maintainers as the registered maintainers of the
holdout projects. Today holdouts still use their legacy maintainer file.

**Alternatives:** a fixed list of holdout names in the code was rejected, because it
drifts from the CSV as projects move to `.project`. Matching on name prefixes was
tried and rejected: it kept "Kubernetes" by accident and hid the two steering
committee projects.
