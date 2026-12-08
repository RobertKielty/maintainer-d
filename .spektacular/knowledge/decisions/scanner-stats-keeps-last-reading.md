---
tags: [fossa, deploy, onboarding]
---

# The scanner onboarding progress page keeps the last good FOSSA reading

The scanner services onboarding stats page (`/onboarding-progress/scanner`, staff only) lists the
projects that have a FOSSA team and an open onboarding issue, one row per project and
service. FOSSA has occasional outages, so the repository figures are read in the
background and recorded in the `scanner_readings` table, one row per project and
service; the page is served from those rows and opens at once.

**A failed read never replaces the last good reading.** It only records the attempt and
a plain-language cause. A row keeps showing its last good figures with their age (marked
out of date after 15 minutes, with "latest read failed" when the newest read failed). A
figure is "unavailable" only when a project has never been read successfully, and a FOSSA
error is never shown as zero.

**Refresh rules:** a reading older than five minutes is read again when the page is
opened; a read that failed less than a minute ago is not retried by polling, but the
Refresh button (POST `/api/scanning/onboarding-stats/refresh`) reads every listed project.
One refresh runs at a time, four projects at once. Rows show a spinner while being read and
the page polls every 2.5 seconds until none is.

**Deploy gotcha:** this release adds a table, so do not use `make image-set` alone. Pin the
images, run `make migrate-schema` (additive: the old code ignores the table), then apply.
The new code needs the table before it starts.

**Definitions:** registered users are `x/y (d%)` with y every invitation sent in any state
and x those accepted whose team assignment is done. Percentages round half up but never
show 0% or 100% unless exact.
