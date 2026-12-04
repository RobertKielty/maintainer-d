#!/usr/bin/env bash
# Runs the maintainerd-migrate-schema Job with nothing else writing to the
# database, then brings every workload back by applying deploy/manifests.
#
#   1. Suspends the DB-writing CronJobs and stops if any Job is still running.
#   2. Scales the DB-writing Deployments to 0 and waits for their pods to exit.
#   3. Runs the migrate Job at the tag pinned in
#      deploy/manifests/kustomization.yaml (scripts/render-job.sh).
#   4. Runs `kubectl apply -k deploy/manifests`, which restores replicas and
#      CronJob suspend flags from git and rolls out the pinned tags.
#
# For a release that changes the schema, pin first (make image-pin TAG=...) so
# step 3 migrates with the new code and step 4 starts the new code on the new
# schema; old code never runs against the new schema.
#
# If anything fails, the workloads stay stopped: old code may not work with a
# half-applied or failed migration. Fix the cause, then re-run this script or
# run `make manifests-apply` to bring them back.
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
NAMESPACE="${NAMESPACE:-maintainerd}"
JOB_FILE="${ROOT_DIR}/deploy/jobs/maintainerd-migrate-schema-job.yaml"
JOB_NAME="maintainerd-migrate-schema"
MIGRATE_TIMEOUT="${MIGRATE_TIMEOUT:-300s}"

# Every workload that reads maintainerd-db-env. The web Deployment talks only
# to web-bff, so it keeps serving (with errors) during the migration.
DB_DEPLOYMENTS=(maintainerd maintainerd-web-bff maintainerd-fossa-poller)
DB_CRONJOBS=(dot-project-sync github-profile-sync)

kc() {
  kubectl -n "${NAMESPACE}" ${KUBECONTEXT:+--context "${KUBECONTEXT}"} "$@"
}

rendered=""
quiesced=false
on_exit() {
  local status=$?
  [[ -n "${rendered}" ]] && rm -f "${rendered}"
  if [[ ${status} -ne 0 && ${quiesced} == true ]]; then
    echo "migrate-schema-safe failed (exit ${status}); DB-writing workloads are left stopped." >&2
    echo "Check: kubectl -n ${NAMESPACE} logs job/${JOB_NAME}" >&2
    echo "Bring them back with: make manifests-apply" >&2
  fi
}
trap on_exit EXIT

# Render before touching the cluster, so a missing pin stops nothing.
rendered=$(mktemp)
"${ROOT_DIR}/scripts/render-job.sh" "${JOB_FILE}" > "${rendered}"
echo "Migrate image: $(grep -m1 -o 'image: .*' "${rendered}" | cut -d' ' -f2)"

quiesced=true
for cj in "${DB_CRONJOBS[@]}"; do
  echo "Suspending CronJob/${cj}"
  kc patch cronjob "${cj}" --type=merge -p '{"spec":{"suspend":true}}'
done

running=$(kc get jobs -o jsonpath='{range .items[?(@.status.active)]}{.metadata.name}{"\n"}{end}')
if [[ -n "${running}" ]]; then
  echo "Jobs still running; wait for them or delete them, then re-run:" >&2
  echo "${running}" >&2
  exit 1
fi

for deploy in "${DB_DEPLOYMENTS[@]}"; do
  echo "Scaling Deployment/${deploy} to 0"
  kc scale deploy "${deploy}" --replicas=0
done
for deploy in "${DB_DEPLOYMENTS[@]}"; do
  selector=$(kc get deploy "${deploy}" -o jsonpath='{.spec.selector.matchLabels.app}')
  kc wait --for=delete pod -l "app=${selector}" --timeout=180s
done

echo "Resolving the node the maintainerd-db volume is attached to"
pv=$(kc get pvc maintainerd-db -o jsonpath='{.spec.volumeName}')
node=$(kubectl ${KUBECONTEXT:+--context "${KUBECONTEXT}"} get volumeattachment \
  -o jsonpath="{range .items[?(@.spec.source.persistentVolumeName==\"${pv}\")]}{.spec.nodeName}{end}")

kc delete job "${JOB_NAME}" --ignore-not-found
if [[ -n "${node}" ]]; then
  echo "Running ${JOB_NAME} on node ${node}"
  kc create -f "${rendered}" --dry-run=client -o json |
    kc patch --local -f - -p "{\"spec\":{\"template\":{\"spec\":{\"nodeName\":\"${node}\"}}}}" -o json |
    kc apply -f -
else
  echo "No attachment node found; running ${JOB_NAME} without pinning"
  kc apply -f "${rendered}"
fi
kc wait --for=condition=complete "job/${JOB_NAME}" --timeout="${MIGRATE_TIMEOUT}"
kc logs "job/${JOB_NAME}"

echo "Applying deploy/manifests to restore workloads at the pinned tags"
kc apply -k "${ROOT_DIR}/deploy/manifests"
for deploy in "${DB_DEPLOYMENTS[@]}"; do
  kc rollout status deploy "${deploy}" --timeout=180s
done
echo "Done. Commit deploy/manifests/kustomization.yaml if the tags changed."
