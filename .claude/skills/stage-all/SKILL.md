---
name: stage-all
description: Stage every pending change in the repo, including untracked files, after checking codegen is current and the tree builds and tests clean, then produce a commit message. Use for "stage all" or "stage everything".
---

# Stage everything

**Never commit or push here**; that is `ship`. To stage only the current change, use `stage`.

1. **Survey**: `git branch --show-current` (if `main`, say so first) and `git status --short`.

2. **Screen the untracked files** and ask before staging any that look like secrets or local config (`.env*`, keys), data dumps, scratch or build output, or a large binary. Mention any change to `.gitignore`.

3. **Refresh codegen**: any schema change → `make gen-core`; then `make gen-api`.

4. **Check the migrations** match the schema files: `make diff` must print "synced with the desired state". If it writes a file instead, look at it: either the schema change has no migration yet, or a table is missing from `database/schema/`. It needs `TEMP_DATABASE_NAME` to be an empty database Atlas may wipe.

5. **Build and test**: `go build ./... && go vet ./... && go test ./...`. Report failures rather than staging over them. If an admin route changed, run `local-update-mcp`.

6. **Stage**: `git add -A`, then show `git diff --cached --stat`.

7. **Give the commit message**: one line, `<type>: <subject>`, lowercase, no scope. If the tree holds several unrelated changes, say so and offer to split them with `stage`.
