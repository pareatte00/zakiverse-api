---
name: stage
description: Stage only the change currently being worked on, leaving unrelated pending work unstaged, verify it is complete, then produce a commit message. Use for "stage this" or "stage and give me a commit msg".
---

# Stage the current change

**Never commit or push here**; that is `ship`. Never `git checkout` / `git restore` a path outside the change. To stage everything, use `stage-all`.

1. **Branch**: `git branch --show-current`. If it is `main`, say so before staging.

2. **Scope from the conversation, not from `git status`.** The set is what this task touched. If a file also carries other work, say so instead of guessing.

3. **Refresh codegen the change requires**: schema → `make gen-core` then `make gen-api` (the user runs `make migrate`); handler, route or code → `make gen-code`, `make gen-api`.

4. **Build and test**: `go build ./... && go vet ./... && go test ./...`. Report failures rather than staging over them. If an admin route changed, run `local-update-mcp`.

5. **Check files that cannot be split** (below). If one carries unrelated work too, show the options and let the user choose.

6. **Stage by explicit path.** Never `git add -A` or `git add .`.

7. **Report both sides**: what was staged and what was left out.

8. **Give the commit message**: one line, `<type>: <subject>`, lowercase, no scope. Types: `feat`, `fix`, `refactor`, `chore`, `doc`.

## Files that cannot be split

- **`database/migrations/atlas.sum`** hashes every `.sql` in the folder, so it and all pending migrations land together.
- **A migration and its `database/schema/*.pg.hcl`**: without the declaration, the next `make diff` writes a `DROP TABLE`.
- **Generated files** (list in CLAUDE.md) are whole-file rewrites. Resolve a conflict in one by regenerating, never by hand.
