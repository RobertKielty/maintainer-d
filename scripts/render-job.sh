#!/usr/bin/env bash
# Prints a one-shot Job manifest from deploy/jobs/ with every ghcr.io/cncf image
# set to the tag pinned in deploy/manifests/kustomization.yaml, so a Job runs
# the same release as the long-lived workloads instead of :latest.
# Fails if the Job uses a ghcr.io/cncf image that has no pin.
set -euo pipefail

ROOT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
KUSTOMIZATION="${KUSTOMIZATION:-${ROOT_DIR}/deploy/manifests/kustomization.yaml}"

if [[ $# -ne 1 ]]; then
  echo "usage: $0 <deploy/jobs/file.yaml>" >&2
  exit 2
fi
job_file="$1"

for f in "${KUSTOMIZATION}" "${job_file}"; do
  if [[ ! -f "${f}" ]]; then
    echo "missing file: ${f}" >&2
    exit 2
  fi
done

# Pass 1 reads the `- name:` / `newTag:` pairs from the kustomization images
# list (the same layout scripts/pin-image-tag.sh writes). Pass 2 rewrites the
# image lines of the Job.
awk '
  FNR == NR {
    if ($0 ~ /^  - name: /) { current = $3; next }
    if ($0 ~ /^    newTag: / && current != "") { pinned[current] = $2; current = "" }
    next
  }
  match($0, /image: [^ ]+/) {
    ref = substr($0, RSTART + 7, RLENGTH - 7)
    repo = ref
    sub(/[:@].*$/, "", repo)
    if (repo in pinned) {
      sub(/image: [^ ]+/, "image: " repo ":" pinned[repo])
    } else if (repo ~ /^ghcr\.io\/cncf\//) {
      print "no pinned tag for " repo " in the kustomization images list" > "/dev/stderr"
      missing = 1
    }
  }
  { print }
  END { exit missing }
' "${KUSTOMIZATION}" "${job_file}"
