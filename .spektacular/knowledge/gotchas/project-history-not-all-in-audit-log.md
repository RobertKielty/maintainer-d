---
tags: [audit-log, dot-project, data-quality]
---

# The audit log cannot date every project's creation or tell you when its GitHub org was set

A project missing from the Audit Log page is not evidence that the project is new or broken. Two gaps explain it.

- **Creation.** The `PROJECT_CREATE` event exists only since commit `827769b` (2026-01-27) and is written only by the web-bff create-project handler (`cmd/web-bff/main.go`). A project created before that, or inserted any other way, has no creation row. `projects.created_at` is the only record of when it was created.
- **GitHub org.** The dot-project sync reads `<projects.git_hub_org>/.project` and nothing else (`Discover` in `dotproject/discovery.go`). A wrong `git_hub_org` therefore makes a project read another project's `.project` repo. `scripts/update-missing-git-hub-orgs.sql` fills an empty `git_hub_org` from the ref URLs and writes no audit row. A `PROJECT_CREATE` row does carry the org in its metadata (`githubOrg.to`), when the row exists.

Two columns look like evidence and are not.

- `projects.updated_at` is bumped by every sync run (`PersistDotProjectSync` in `db/store_impl.go`), so it cannot date a change to `git_hub_org`.
- `dot_project_repo_ref`, `dot_project_project_ref` and `dot_project_yaml_ref` are overwritten by every sync from whatever `git_hub_org` says. They mirror the org; they do not confirm it.

`maintainer_ref` is the one ref column the sync leaves alone, so it is the best clue to the org the project was created with.

To investigate a project that reads the wrong `.project` repo, query `projects` directly: compare `created_at`, `git_hub_org` and `maintainer_ref` for every project sharing that `git_hub_org`.
