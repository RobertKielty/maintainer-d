#!/usr/bin/env bash
# Runs the maintainer-d web stack locally for development:
#   pg  - Postgres 16 in rootless Podman (named volume, survives restarts)
#   bff - web-bff (Go API) in test mode on 127.0.0.1:${BFF_PORT}
#   web - Next.js dev server on 127.0.0.1:${WEB_PORT}
# Each long-running process gets its own tmux window. The DB is seeded with
# test data from cmd/web-bff-seed only - never a production dump.
#
# Usage: scripts/run-local-web.sh [up|down|status|reset]
#   up     (default) start whatever isn't running, migrate + seed (idempotent)
#   down   stop the windows and the Postgres container (volume is kept)
#   status show windows, container and listeners
#   reset  down, drop the local schema, then up (fresh seed)
#
# RUN_LOCAL_WEB_PRESERVE_ENV=true keeps existing env vars (FOSSA_*, LFX_*,
# GITHUB_API_TOKEN, BFF_*, ...) instead of forcing local-safe defaults.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

PG_CONTAINER="${PG_CONTAINER:-maintainerd-pg}"
PG_VOLUME="${PG_VOLUME:-maintainerd-pgdata}"
PG_IMAGE="${PG_IMAGE:-docker.io/library/postgres:16}"
PG_PORT="${PG_PORT:-55432}"
# Same defaults as scripts/psql-local-maintainerd.sh.
PG_USER="${MD_DB_USER:-rk}"
PG_PASSWORD="${MD_DB_PASSWORD:-localpass}"
PG_DB="${MD_DB_NAME:-maintainerd_local}"
BFF_PORT="${BFF_PORT:-8001}"
WEB_PORT="${WEB_PORT:-3000}"
PRESERVE_ENV="${RUN_LOCAL_WEB_PRESERVE_ENV:-false}"

# Keyword form: web-bff logs a redacted summary of it (redactPostgresDSN).
DSN="host=127.0.0.1 port=${PG_PORT} user=${PG_USER} password=${PG_PASSWORD} dbname=${PG_DB} sslmode=disable"
if [ "$PRESERVE_ENV" = "true" ] && [ -n "${MD_DB_DSN:-}" ]; then
  DSN="$MD_DB_DSN"
fi

# Env vars that could point the local stack at real services or another DB.
UNSAFE_VARS=(MD_DB_PATH FOSSA_API_BASE FOSSA_API_TOKEN GITHUB_API_TOKEN
  LFX_BASE_URL LFX_USERNAME LFX_EMAIL LFX_PASSWORD LFX_CLIENT_ID LFX_CLIENT_SECRET
  BFF_ALLOW_LIVE_FOSSA SESSION_COOKIE_DOMAIN)

log() { printf '\033[1m[run-local-web]\033[0m %s\n' "$*"; }
die() { log "ERROR: $*" >&2; exit 1; }

for tool in tmux podman go npm curl; do
  command -v "$tool" >/dev/null 2>&1 || die "$tool not found on PATH"
done

# tmux session: the current one if we're inside tmux, else the most recently
# used session, else a new detached session called "maintainerd".
if [ -n "${LOCAL_WEB_TMUX_SESSION:-}" ]; then
  SESSION="$LOCAL_WEB_TMUX_SESSION"
elif [ -n "${TMUX:-}" ]; then
  SESSION="$(tmux display-message -p '#S')"
else
  SESSION="$(tmux list-sessions -F '#{session_activity} #{session_name}' 2>/dev/null | sort -rn | head -1 | cut -d' ' -f2- || true)"
  SESSION="${SESSION:-maintainerd}"
fi

ensure_session() {
  tmux has-session -t "=$SESSION" 2>/dev/null || tmux new-session -d -s "$SESSION" -n shell
}

# Prints "alive", "dead" or "" for a named window.
window_state() {
  tmux list-panes -s -t "=$SESSION" -F '#{window_name} #{pane_dead}' 2>/dev/null |
    awk -v n="$1" '$1==n { print ($2=="1" ? "dead" : "alive"); exit }'
}

# start_window NAME DIR CMD...  (CMD is exec'd via bash -c with safe quoting)
start_window() {
  local name="$1" dir="$2"; shift 2
  local state; state="$(window_state "$name")"
  if [ "$state" = "alive" ]; then
    log "tmux window '$name' already running in session '$SESSION'; leaving it"
    return 0
  fi
  [ "$state" = "dead" ] && tmux kill-window -t "=$SESSION:=$name"
  local cmd; cmd="$(printf '%q ' "$@")"
  tmux new-window -d -t "=$SESSION:" -n "$name" -c "$dir" "$cmd"
  tmux set-option -w -t "=$SESSION:=$name" remain-on-exit on
  log "started tmux window '$name' in session '$SESSION'"
}

kill_window() {
  if [ -n "$(window_state "$1")" ]; then
    tmux send-keys -t "=$SESSION:=$1" C-c 2>/dev/null || true
    sleep 1
    tmux kill-window -t "=$SESSION:=$1" 2>/dev/null || true
    log "stopped tmux window '$1'"
  fi
}

wait_for() { # wait_for DESC SECONDS CMD...
  local desc="$1" secs="$2"; shift 2
  local i
  for ((i = 0; i < secs; i++)); do
    if "$@" >/dev/null 2>&1; then return 0; fi
    sleep 1
  done
  die "timed out after ${secs}s waiting for $desc (check its tmux window)"
}

go_db() { # run a Go command against the local DB
  env -u MD_DB_PATH MD_DB_DRIVER=postgres MD_DB_DSN="$DSN" "$@"
}

pg_up() {
  if [ "$(window_state pg)" != "alive" ]; then
    # A container left over from an unclean VM shutdown blocks --name reuse.
    podman rm -f "$PG_CONTAINER" >/dev/null 2>&1 || true
    podman volume exists "$PG_VOLUME" || podman volume create "$PG_VOLUME" >/dev/null
    podman image exists "$PG_IMAGE" || podman pull "$PG_IMAGE"
  fi
  start_window pg "$ROOT" podman run --rm --name "$PG_CONTAINER" \
    -p "127.0.0.1:${PG_PORT}:5432" \
    -e POSTGRES_USER="$PG_USER" -e POSTGRES_PASSWORD="$PG_PASSWORD" -e POSTGRES_DB="$PG_DB" \
    -v "${PG_VOLUME}:/var/lib/postgresql/data" \
    "$PG_IMAGE"
  log "waiting for Postgres on 127.0.0.1:${PG_PORT}"
  wait_for "Postgres" 90 podman exec "$PG_CONTAINER" pg_isready -h 127.0.0.1 -U "$PG_USER" -d "$PG_DB"
}

db_prepare() {
  log "migrating schema (cmd/migrate)"
  go_db go run ./cmd/migrate
  log "seeding test data (cmd/web-bff-seed)"
  go_db go run ./cmd/web-bff-seed -driver postgres -dsn "$DSN"
}

db_reset() {
  case "$DSN" in
    "host=127.0.0.1 "*|"host=localhost "*|postgres://*@127.0.0.1:*|postgres://*@localhost:*) ;;
    *) die "refusing to reset a non-local database: DSN host is not 127.0.0.1/localhost" ;;
  esac
  log "dropping local schema (cmd/testdb-reset)"
  go_db go run ./cmd/testdb-reset
}

web_deps() {
  if [ ! -d web/node_modules ] || [ web/package-lock.json -nt web/node_modules/.package-lock.json ]; then
    # clo-ui is a git dependency whose prepare script runs `yarn build`
    # (see .github/workflows/web-bdd.yml), so npm ci needs yarn on PATH.
    command -v yarn >/dev/null 2>&1 ||
      die "yarn is required to build the clo-ui git dependency; install it with: sudo dnf install yarnpkg"
    log "installing web dependencies (npm ci)"
    (cd web && NPM_CONFIG_UPDATE_NOTIFIER=false npm ci)
  fi
}

bff_up() {
  local -a envargs=()
  if [ "$PRESERVE_ENV" != "true" ]; then
    local v; for v in "${UNSAFE_VARS[@]}"; do envargs+=(-u "$v"); done
  fi
  envargs+=(
    BFF_ADDR="127.0.0.1:${BFF_PORT}"
    MD_DB_DRIVER=postgres
    MD_DB_DSN="$DSN"
    BFF_TEST_MODE=true
    WEB_APP_BASE_URL="http://localhost:${WEB_PORT}"
    GITHUB_OAUTH_REDIRECT_URL="http://localhost:${BFF_PORT}/auth/callback"
    GITHUB_OAUTH_CLIENT_ID="${GITHUB_OAUTH_CLIENT_ID:-dev-client}"
    GITHUB_OAUTH_CLIENT_SECRET="${GITHUB_OAUTH_CLIENT_SECRET:-dev-secret}"
    SESSION_COOKIE_SECURE=false
  )
  if [ "$PRESERVE_ENV" != "true" ]; then
    envargs+=(GITHUB_OAUTH_CLIENT_ID=dev-client GITHUB_OAUTH_CLIENT_SECRET=dev-secret)
  fi
  start_window bff "$ROOT" env "${envargs[@]}" go run ./cmd/web-bff
}

web_up() {
  start_window web "$ROOT/web" env \
    NEXT_PUBLIC_BFF_BASE_URL="http://localhost:${BFF_PORT}" \
    NEXT_TELEMETRY_DISABLED=1 NPM_CONFIG_UPDATE_NOTIFIER=false \
    npx next dev -H 127.0.0.1 -p "$WEB_PORT"
}

cmd_up() {
  ensure_session
  pg_up
  [ "${1:-}" = "reset" ] && db_reset
  db_prepare
  bff_up
  web_deps
  web_up
  log "waiting for web-bff on :${BFF_PORT} (first go build can take a minute)"
  wait_for "web-bff" 300 curl -fsS "http://127.0.0.1:${BFF_PORT}/healthz"
  log "waiting for Next.js on :${WEB_PORT}"
  wait_for "Next.js" 300 curl -fsS -o /dev/null "http://127.0.0.1:${WEB_PORT}/"
  cat <<EOF

  Ready (tmux session '$SESSION', windows: pg, bff, web)
    Web app : http://localhost:${WEB_PORT}
    web-bff : http://localhost:${BFF_PORT}  (healthz: /healthz)
    Postgres: ${PG_DB} on 127.0.0.1:${PG_PORT} (scripts/psql-local-maintainerd.sh -i)
    Test login: http://localhost:${BFF_PORT}/auth/test-login?login=staff-tester
                (maintainers: antonio-example, renee-sample, ...)

EOF
}

cmd_down() {
  kill_window web
  kill_window bff
  podman stop -t 10 "$PG_CONTAINER" >/dev/null 2>&1 || true
  kill_window pg
  log "stopped; volume '$PG_VOLUME' kept"
}

cmd_status() {
  echo "tmux session: $SESSION"
  tmux list-panes -s -t "=$SESSION" -F '  #{window_name}: #{?pane_dead,DEAD,running}' 2>/dev/null |
    grep -E '^  (pg|bff|web):' || echo "  (no pg/bff/web windows)"
  echo "container:"; podman ps -a --filter "name=^${PG_CONTAINER}$" --format '  {{.Names}} {{.Status}} {{.Ports}}'
  echo "volume:"; podman volume ls --filter "name=^${PG_VOLUME}$" --format '  {{.Name}}'
  echo "listeners:"; ss -ltn 2>/dev/null | awk -v p=":(${PG_PORT}|${BFF_PORT}|${WEB_PORT})$" '$4 ~ p { print "  " $4 }'
}

case "${1:-up}" in
  up) cmd_up ;;
  down) cmd_down ;;
  status) cmd_status ;;
  reset) cmd_down; cmd_up reset ;;
  -h|--help|help) sed -n '2,16p' "$0" | sed 's/^# \{0,1\}//' ;;
  *) die "unknown command: $1 (use up|down|status|reset)" ;;
esac
