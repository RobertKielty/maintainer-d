---
tags: [migration, deploy, project-teams]
---

# make migrate-schema-safe quiesces only the server, so other workloads run against a changing schema

`make migrate-schema-safe` scales `deploy/maintainerd` to 0, runs the migrate Job, waits for it, then scales `maintainerd` back to 1. It does not touch `maintainerd-fossa-poller`, `maintainerd-web-bff` or the `github-profile-sync` CronJob. Only `cmd/migrate` creates schema, so whichever way you order a release, some pods run against a schema they do not expect.

Two further traps:

- Scaling back to 1 restarts the old server image against the new schema when the migrate step comes before the image roll.
- The migrate Job (`deploy/jobs/maintainerd-migrate-schema-job.yaml`) uses `ghcr.io/cncf/maintainerd-migrate:latest` with `imagePullPolicy: Always` and is not in the kustomization, so any later code merge to `main` changes what it runs. Pin it for a release.

`OPS.MD` lists Release (step 4) before Migrate (step 5) for the project-teams rebuild. For a migration that drops tables the old pods use, the safer order is:

1. Pin the images (`make image-pin TAG=<tag>`, which edits the file only).
2. Take a fresh `pg_dump`; it is the rollback.
3. Scale the server and the poller to 0 and confirm no profile-sync Job is running.
4. Run the migrate Job from the pinned tag.
5. `make manifests-apply`, which also restores the replica counts.

Old web-bff pods fail against the dropped `maintainer_projects` table until they are replaced, so keep the gap between steps 4 and 5 short.
