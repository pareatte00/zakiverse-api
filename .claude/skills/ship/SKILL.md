---
name: ship
description: Commit finished work as one commit per piece of work, with a message that records what changed for players and admins, and push the feature branch. Never pushes main. Use for "commit and push" or "ship it".
---

# Ship work

To only stage and write a message, use `stage` / `stage-all`.

## Rules

- **Push the feature branch only.** On `main`, create a branch first. Merging into or pushing `main` happens only when the user asks for exactly that.
- **Never force-push**, and never rebase or reset pushed commits. If a push is rejected, fetch, merge, test and push again.
- **One commit = one piece of work**, and each one builds and passes tests on its own.
- **Never `git stash pop` blindly**: the stash may hold the user's own work. Apply only an entry you made, found by its message.

## Steps

1. **Sync**: `git fetch origin`; if `origin/main` moved, merge it into the branch. Regenerate conflicted generated files; rebuild `atlas.sum` with `make hash`.
2. **Split** the working tree into pieces, one line each with their files. Order them so every step builds. If two pieces share a generated file that can't be separated, commit them together and say so.
3. **Per piece**: stage by path, regenerate, `go build ./... && go vet ./... && go test ./...`, commit.
4. **Check the other repo**: if a route or field changed, `zakiverse-gg` needs a matching commit. Name it in the report; the two must be deployed together.
5. **Push**: `git push -u origin HEAD`.
6. **Report** each commit hash and subject, the checks run, new migrations or env settings the deploy needs, and anything left uncommitted.

## Commit message

```
<type>: <subject>

- <what changed, one line per point, file or endpoint named>
Player: <what a player notices> | none
Admin: <what an admin gets> | none
```

Types: `feat`, `fix`, `refactor`, `chore`, `doc`, `revert`. Lowercase subject, no scope. Add the co-author line the session asks for.
