# One-shot Jobs

Each file here is a Kubernetes `Job` (sometimes with a `ConfigMap`) that runs once, by hand, for a specific task such as a schema migration or a backfill.

**Never apply this directory wholesale.** Jobs carry `ttlSecondsAfterFinished`, so once a finished Job is cleaned up, re-applying the file runs it again. That is why these files live outside `deploy/manifests/`, which `make manifests-apply` (and any future GitOps reconciler) applies in full.

Run one Job:

```bash
kubectl -n maintainerd delete job <job-name> --ignore-not-found   # Job specs are immutable
scripts/render-job.sh deploy/jobs/<file>.yaml | kubectl -n maintainerd apply -f -
kubectl -n maintainerd logs -f job/<job-name>
```

The files say `:latest`. `scripts/render-job.sh` replaces every `ghcr.io/cncf` image with the tag pinned in `deploy/manifests/kustomization.yaml`, so a Job runs the same release as the long-lived workloads, and it fails if an image has no pin. Applying a file directly with `-f` runs whatever `:latest` happens to be.

Makefile shortcuts: `make migrate-schema`, `make migrate-schema-safe`, `make onboarding-backfill-job`, `make github-profile-sync-run`.

## maintainerd-migrate-schema is destructive once per database

The first run of `maintainerd-migrate-schema-job.yaml` after the project-teams change (cncf/maintainer-d#172) moves every `maintainer_projects` link into `project_teams` / `project_team_maintainers`, then **drops** `maintainer_projects` and `maintainers.maintainer_status` in the same transaction. Take a production backup and rehearse against a local restore first. Later runs skip the backfill because the old table is gone. Run it with `make migrate-schema-safe`, which stops every DB-writing workload first (see OPS.MD, "Run schema migrations").

## maintainerd-lfx-observation-soft-delete (project-teams rebuild)

`maintainerd-lfx-observation-soft-delete-job.yaml` soft-deletes every live `lfx` identity observation so the rebuild regenerates them (`make lfx-observation-soft-delete-job`). Run it once, after the backup and after `maintainerd-migrate-schema`. It prints a `run_at` timestamp: record it, because restoring is `UPDATE maintainer_identity_observations SET deleted_at = NULL WHERE source = 'lfx' AND deleted_at = '<run_at>'`. A second run changes nothing. The full order is in OPS.MD, "Rebuild maintainer data under project teams".
