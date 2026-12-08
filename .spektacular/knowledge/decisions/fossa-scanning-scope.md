---
tags: [fossa, maintainers, onboarding]
---

# Which repositories a project must scan, and how the report treats them

Every CNCF project repository that delivers an artifact an end user could deploy
must be scanned and must comply with the CNCF third-party licence policy. Demo,
documentation and other repositories that deliver no artifact need not be, and
projects are generally advised to remove such repositories. Whether a project is
fully covered is a human judgement made project by project; maintainer-d does not
decide it.

**What the FOSSA section reports:** how many of the project's active maintainers are
on its FOSSA team (maintainers onboarded), and how many of its GitHub repositories
are imported and added to the team, each with a percentage, plus the list of
repositories not yet imported. The `.project` repository (governance metadata) and
archived repositories are left out of the figure and the lists. Nothing else is
excluded automatically, so a demo repository shows as not imported and staff judge it.

**Out of scope:** licence findings per repository. They change whenever a project
adds a third-party component, and keeping its dependencies compliant is the
project's own responsibility; onboarding only has to get users in, repositories
imported and added to the team.

**Other scanners:** a project may use Snyk instead of FOSSA, or both. The report is
labelled by service and built behind a per-service interface (`/scanning/fossa`),
and the service and remote team records already carry a service, so Snyk can be
added beside FOSSA without changing it. Snyk is the next piece of work after FOSSA.

**Gotcha fixed:** the FOSSA client's imported-repository call used to return only the
first page (ten repositories) and read an error response as an empty list, so a
FOSSA failure looked like "nothing imported".
