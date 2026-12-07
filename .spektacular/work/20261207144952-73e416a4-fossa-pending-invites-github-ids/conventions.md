The project's knowledge base records no always-applied conventions. The repository's own guidance in AGENTS.md applies instead:
- **Web UI theme rule: every UI change must work in light and dark, using `globals.css` variables and the existing `data-theme` mechanism** — the new card, buttons, hints and confirmation text are new UI.
- **Keep changes minimal and focused; match existing Go and TypeScript style; no unrelated refactors** — only the two tables, one shared card component and one backend struct change.
- **Commit messages use the "This is the change that…" style, signed off (`-s`)** — applies to every commit in the build.
- **Postgres only for backend tests and code** — the Go test for the new flags follows the existing Postgres-container pattern.
