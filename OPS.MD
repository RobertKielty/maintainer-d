# Operations Guide (Goal-Oriented)

This guide is organized by outcomes. Use it as a checklist when operating maintainer-d in production or development.

## Deploy the maintainerd server

Goal: Deploy the API server and supporting resources.

1) Apply namespace, registry secret, and SOPS secrets:
```
make ensure-ns
make apply-ghcr-secret
make sops-apply-web-secrets
```

2) Apply Kubernetes manifests:
```
make manifests-apply
```
`deploy/manifests/` contains only long-lived resources, so re-applying it is safe. One-shot Jobs live in `deploy/jobs/` and are never applied by `manifests-apply` (see "Run a one-shot job" below).

`manifests-apply` runs `kubectl apply -k deploy/manifests`. The image tags that run in production are pinned in `deploy/manifests/kustomization.yaml` (`images:`), not in the individual files, so never apply those files with `-f`: that would deploy `:latest`. Check for drift between git and the cluster with:
```
make manifests-diff   # no output means the cluster matches git
```

3) Verify:
```
kubectl -n maintainerd get pvc,deploy,svc,ing
```

## Release new images

Goal: Deploy a new build and record it in git.

1) Merge to main. The **Images** workflow (`.github/workflows/images.yml`) builds every image and pushes it to `ghcr.io/cncf/<name>` as `:main-<sha7>` and `:latest`. The run summary shows the tag. Merges that touch only docs or `deploy/` don't build.

2) From an up-to-date main checkout, pin the tag and apply:
```
make image-set TAG=main-<sha7>       # every Deployment and CronJob
make web-image-set TAG=main-<sha7>   # or a single service
```
This rewrites `newTag` in `deploy/manifests/kustomization.yaml` and runs `manifests-apply`. To prepare the change without touching the cluster, use `make image-pin TAG=main-<sha7>`.

3) Commit `deploy/manifests/kustomization.yaml` on a branch and open a PR so git records what is running.

To roll back, revert that commit and run `make manifests-apply`.

Local builds still work for emergencies and push to the same repositories (they need a token with `write:packages` on the cncf org):
```
TAG=main-$(git rev-parse --short HEAD)-$(date -u +%a-%b-%d-%Y | tr a-z A-Z)
make images-build TAG=$TAG && make images-push TAG=$TAG
```

## Run schema migrations

Goal: Apply database schema changes safely without re-importing data.

1) Make sure the migrate image is current. CI pushes `ghcr.io/cncf/maintainerd-migrate:latest` on every merge to main that changes code, and the job uses `:latest`. To build locally instead:
```
make migrate-image-push TAG=<tag>   # builds first
```

2) Apply the migrate job manifest:
```
kubectl -n maintainerd apply -f deploy/jobs/maintainerd-migrate-schema-job.yaml
```

3) Wait for completion:
```
kubectl -n maintainerd wait --for=condition=complete job/maintainerd-migrate-schema --timeout=5m
```

4) Check logs:
```
kubectl -n maintainerd logs job/maintainerd-migrate-schema
```

5) Cleanup (optional):
```
kubectl -n maintainerd delete job/maintainerd-migrate-schema
```

## Run a one-shot job

Goal: Run a migration, backfill or other one-off task without touching the long-lived resources.

One-shot Jobs live in `deploy/jobs/`. Apply exactly one file, on purpose; never apply the directory wholesale. A Job's spec is immutable, so delete any previous run first:
```
kubectl -n maintainerd delete job <job-name> --ignore-not-found
kubectl -n maintainerd apply -f deploy/jobs/<file>.yaml
kubectl -n maintainerd logs -f job/<job-name>
```

Makefile shortcuts exist for some of them: `make migrate-schema`, `make onboarding-backfill-job`, `make github-profile-sync-run`.

## Report .project team drift and size LFX lookups

Goal: See which projects' `.project` maintainers files have teams that look like former maintainers or reviewers but are still managed, and how large the largest managed roster is.

Both scripts are read-only and work from the cached `maintainers.yaml` bodies:
```
MD_DB_PASSWORD=... ./scripts/psql-maintainerd.sh -f scripts/report-dot-project-team-drift.sql
MD_DB_PASSWORD=... ./scripts/psql-maintainerd.sh -f scripts/report-dot-project-team-sizing.sql
```
Use `./scripts/psql-local-maintainerd.sh -f ...` against the local database. Each drift row is a fix to raise against that project's `.project` repo: add `managed: false` to the team, as cncf/automation#602 expects. Set `LFX_MAX_LOOKUPS` on refill runs to at least the largest "managed_members" value from the sizing report.

## Rebuild maintainer data under project teams

Goal: Move production from stored maintainer status to `.project` project teams (cncf/maintainer-d#172, folding in #171), then regenerate team memberships and LFX identity results.

What changes: the first `maintainerd-migrate-schema` run after this release backfills `project_teams` / `project_team_maintainers` from `maintainer_projects` and then **drops** `maintainer_projects` and `maintainers.maintainer_status`. That cannot be undone in place; the backup is the rollback.

1. **Optional cleanup.** If the `maintainer-d` test project created during live end-to-end testing is still present, delete it first so it stays out of the backfill: `MD_DB_PASSWORD=... ./scripts/psql-maintainerd.sh -f scripts/delete-maintainer-d-project.sql` (dry run), then again with `-v apply=true`.
2. **Back up** with `pg_dump` as in "Take a copy of the data in the database", and keep the dump file.
3. **Rehearse locally.** Restore the dump into `maintainerd_local` (`pg_restore --clean --no-owner -d maintainerd_local maintainerd-prod.dump` against `127.0.0.1:55432`). Then, against it, run `go run ./cmd/migrate`, then `./scripts/psql-local-maintainerd.sh -f sql/migrations/2026_11_27_soft_delete_lfx_identity_observations.sql`, then a local `go run ./cmd/dot-project-sync`. Check the result with the queries in steps 9 and 10. Do not continue if the migrate log reports errors.
4. **Release.** `make image-set TAG=<tag>`, commit `deploy/manifests/kustomization.yaml`, then `make manifests-apply`. The migrate image must be the one built from this change.
5. **Migrate.** `make migrate-schema-safe`. Its log line "project-teams backfill: …" reports adopted and unadopted projects, teams, memberships, dropped retired/archived links, and `.project` handles with no maintainer row yet (sync creates those).
6. **Soft-delete LFX results.** `make lfx-observation-soft-delete-job`. **Record the printed `run_at`**; it is the restore key (step 11).
7. **Size the lookup cap.** `MD_DB_PASSWORD=... ./scripts/psql-maintainerd.sh -f scripts/report-dot-project-team-sizing.sql`, then set `N` to at least the largest "managed_members" value.
8. **Refill.** The CronJob stays suspended. Start manual runs with the cap raised:
   ```
   job="dot-project-sync-manual-$(date +%s)"
   kubectl -n maintainerd create job --from=cronjob/dot-project-sync "$job" --dry-run=client -o yaml \
     | kubectl set env --local -f - LFX_MAX_LOOKUPS=N -o yaml \
     | kubectl -n maintainerd apply -f -
   kubectl -n maintainerd logs -f "job/$job"
   ```
   Each run stops at `DOT_PROJECT_SYNC_TIMEOUT` (50m), and an LFX 401 or 429 aborts the whole run. Projects synced least recently go first, so repeat until every project has synced since the migration:
   ```
   SELECT count(*) FROM projects
   WHERE deleted_at IS NULL AND (dot_project_last_synced_at IS NULL OR dot_project_last_synced_at < '<migration time>');
   ```
9. **Check teams.** Every project with a parseable cached file should have dot-project teams:
   ```
   SELECT p.id, p.name FROM projects p JOIN dot_project_sync_states s ON s.project_id = p.id
   WHERE p.deleted_at IS NULL AND s.maintainers_file_body IS NOT NULL AND s.parse_error IS NULL
     AND NOT EXISTS (SELECT 1 FROM project_teams pt WHERE pt.project_id = p.id AND pt.source = 'dot-project' AND pt.deleted_at IS NULL);
   ```
   An empty result is the goal. Any row means a parse problem or a run that has not reached that project yet.
10. **Optional enrich-all sweep.** One run with `LFX_ENRICH_ALL_MAINTAINERS=true` (same `kubectl set env` pattern) picks up active maintainers who are named in no `.project` file.
11. **Drift report.** `MD_DB_PASSWORD=... ./scripts/psql-maintainerd.sh -f scripts/report-dot-project-team-drift.sql`. Each row is a `managed: false` fix to raise against that project's `.project` repo (see "Report .project team drift and size LFX lookups").

Restoring the previous LFX results (only if needed):
```
UPDATE maintainer_identity_observations SET deleted_at = NULL
WHERE source = 'lfx' AND deleted_at = '<run_at from step 6>';
```
Restoring the old schema means restoring the step 2 backup.

## Ingress controller

ingress-nginx runs in the `ingress-nginx` namespace as `Deployment/ingress-nginx-controller` (v1.13.2). It was installed with `kubectl apply` of the upstream static deploy manifest, not Helm, and is not managed from this repo.

## Take a copy of the data in the database

Goal: Export a snapshot of the production Postgres database.

Run a one-off `pg_dump` from a pod:
```
PGPASSWORD="<password>" \
kubectl -n maintainerd run pgdump --rm -i --restart=Never \
  --image=postgres:16-alpine \
  --env="PGPASSWORD=$PGPASSWORD" -- \
  pg_dump "host=<db-host> port=5432 user=<db-user> dbname=maintainerd sslmode=require" \
  --format=custom --no-owner --no-privileges > maintainerd-prod.dump
```

## Deploy the web app for staff

Goal: Deploy web + BFF to production.

CI builds both images on merge to main (see "Release new images" above). Pin and apply them:
```
make web-image-set TAG=main-<sha7>
make web-bff-image-set TAG=main-<sha7>
```
Then commit `deploy/manifests/kustomization.yaml`. `make web-release TAG=<tag>` still builds and pushes both locally first.

## Manage secrets (dev vs production)

### Dev secrets (local .envrc)
- `.envrc` is dev-only.
- Generate and apply the dev env secret:
```
make env
make apply-env
```

### Production secrets (SOPS)
We store encrypted secrets in `deploy/secrets/`.

1) Create plaintext secrets (once) and encrypt:
```
mkdir -p deploy/secrets
cp deploy/templates/maintainerd-web-env.yaml.tmpl deploy/secrets/maintainerd-web-env.yaml
cp deploy/templates/maintainerd-web-bff-env.yaml.tmpl deploy/secrets/maintainerd-web-bff-env.yaml
cp deploy/templates/maintainerd-db-env.yaml.tmpl deploy/secrets/maintainerd-db-env.yaml
cp deploy/templates/maintainerd-bootstrap-env.yaml.tmpl deploy/secrets/maintainerd-bootstrap-env.yaml
# fill in values, then:
make sops-encrypt-web-secrets SOPS_AGE_KEY=age1...
make sops-encrypt-bootstrap-secrets SOPS_AGE_KEY=age1...
```

2) Apply encrypted secrets:
```
make sops-apply-web-secrets SOPS_AGE_KEY_FILE=~/.config/sops/age/keys.txt
make sops-apply-bootstrap-secrets SOPS_AGE_KEY_FILE=~/.config/sops/age/keys.txt
```

## License
[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2FRobertKielty%2Fmaintainerd.svg?type=large)](https://app.fossa.com/projects/git%2Bgithub.com%2FRobertKielty%2Fmaintainerd?ref=badge_large)
