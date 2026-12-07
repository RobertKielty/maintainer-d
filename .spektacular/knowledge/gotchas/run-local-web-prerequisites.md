---
tags: [local-dev, npm, yarn]
---

# scripts/run-local-web.sh picks up your exported MD_DB_* values and needs yarn plus a git-dependency allowance

Three things stop or surprise `make local-up` on a developer machine:

1. **Credentials come from your environment.** The script uses `MD_DB_USER` and `MD_DB_PASSWORD` for the local Postgres container, falling back to `rk` / `localpass` only when they are unset. If those variables hold real values from another database, they become the local container's credentials. Start it with `MD_DB_USER=rk MD_DB_PASSWORD=localpass MD_DB_NAME=maintainerd_local` and unset `MD_DB_DSN`, `MD_DB_HOST` and `MD_DB_PORT` for that run. The DSN host itself is fixed to `127.0.0.1`.
2. **yarn must be on PATH.** `npm ci` builds the `clo-ui` git dependency with yarn, and the script stops with `yarn is required` before starting the web server (Postgres and the bff are already running by then). `sudo dnf install yarnpkg` works; so does `npm install -g yarn` under an nvm-managed node, which needs no root.
3. **npm 12 refuses git dependencies by default.** `allow-git` defaults to `none`, so `npm ci` fails with `EALLOWGIT` on `clo-ui` (`github:cncf/clo-ui` in `web/package.json`). Set `npm_config_allow_git=root` for the run, which allows git packages declared by the root project only, without changing the npm config.

Re-running `scripts/run-local-web.sh up` is safe after fixing any of these: it leaves running tmux windows alone and the migrate and seed steps are idempotent.

The same trust in the environment applies to `scripts/psql-local-maintainerd.sh` and to `scripts/merge-safe-duplicate-maintainers.sh --env local`, which goes through it. Despite the name, "local" only means 127.0.0.1:55432 when `MD_DB_HOST`, `MD_DB_PORT`, `MD_DB_NAME`, `MD_DB_USER` and `MD_DB_PASSWORD` are unset; exported values win. Before a dry run, check the host and port, or override all five on the command line.
