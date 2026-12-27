# zakiverse-api

Go 1.26 / Gin / go-jet / PostgreSQL 18 API for Zakiverse, an anime card-collecting game. The frontend (player app and admin dashboard) is the sibling repo `zakiverse-gg`. Structure and conventions follow gamepleng-api; login is Firebase, with Discord and Google.

## Never edit: auto-generated files

Edit the source they derive from, not the output.

- `database/zakiverse-db/public/**` (jet): `make gen-jet`, from the Postgres schema
- `database/model/base.go`: `make gen-model`, from jet models
- `database/model/patch.go`: `make gen-patch`, from jet models
- `core/code/generated.go`: `make gen-code`, from `core/code/*.go` annotations
- `core/permission/routes.gen.go`: `make gen-permission`, from `src/router/*.go`
- `docs/openapi.json`: `make gen-openapi`, from handlers and routers

Custom methods on model types go in **sibling** files (`database/model/card.go` next to `base.go`).

## Codegen workflow after schema or annotation changes

Order matters; later steps fail if an earlier one was skipped:
1. `make migrate`: atlas diff + apply, writes `database/migrations/YYYYMMDDHHMMSS.sql`
2. `make gen-core`: jet → model → patch → code
3. `make gen-api`: permission → openapi

After changing handlers, routes or `core/code/*.go`: run `make gen-api` (and `make gen-code` for codes).

- `make migrate` changes the database named in `.env`. The user runs it; don't run it for them.
- A database created before migrations existed ("connected database is not clean") needs `make apply-existing` once. `entrypoint.sh` does the same on deploy.
- Run codegen through `make`. Calling the openapi generator by hand from Git Bash rewrites `-prefix /v1` into a Windows path; the generator refuses that.
- A new enum value cannot be added and used in the same migration. Split it into two.

**Admin MCP:** every change to an admin route also runs the `local-update-mcp` skill. The AI-facing server at `/mcp` ([docs/admin_mcp.md](docs/admin_mcp.md), tools in `core/adminmcp`) must keep up, and `go test ./core/adminmcp` fails on admin routes it cannot call.

**Frontend:** `zakiverse-gg` has hand-written API types in `src/lib/api/db/`. A changed route, field or error is not finished until they match.

## Layering and dependency direction

Strict top-down: `router → middleware → handler → service → repository → database`.

- One operation per file at every layer (`create_one.go`, `find_all.go`, …).
- Business rules and validation against the database live in **service**, never in handler or repository.
- Outbound clients (`src/outbound`, Discord, Firebase) are injected into service, not called from handlers.
- Multi-table writes run inside `repo.TxFuncCode(ctx, func(tx *Repository) code.I { ... })`.
- Response structs shared by several handlers live in `src/handler/model`.
- Map constraint errors with `src/repository/pg_error` (`IsUniqueViolation`, `IsFKViolation`) to a typed code; a constraint the user can hit must never surface as a 500.

## Auth

- Firebase holds the session. Clients send a Firebase ID token or session cookie as the bearer token.
- Discord: `POST /v1/auth/discord` checks the Discord code and returns a Firebase custom token (Firebase has no Discord sign-in). Google: the client signs in with Firebase, then `POST /v1/auth/native` creates the account on first login.
- An email already used by the other sign-in is refused (`AUTH-002`), never linked: Discord emails may be unverified.
- `firebaseUIDFromDiscordID` must keep matching the `account_firebase_uid` migration, or existing players lose their accounts.
- `JWT_SECRET` only signs the admin MCP server's own calls to the API.
- `FIREBASE_AUTH_EMULATOR_HOST` runs against a local Auth emulator, which accepts unsigned tokens; config refuses it outside `DEPLOY_MODE=development`.
- Every `/v1` route needs `X-System-Key` (`AuthSystemServiceKey`). Signed-in routes add `AuthFirebase`, admin routes add `EnforcePermission`.
- `AuthFirebase` reads the account on each request, so role changes apply at once.

## Annotation contract (for codegen)

The parsers match exact strings. Drift means a broken spec or permission registry.

**One operation per handler file.** The generator scans the whole **file** for annotated structs, so a second `@Uri`/`@Query`/`@Request` in it is merged into every operation there. Green build, wrong spec.

**Admin handlers tag `// @Tag Admin / <Domain>`**, never the bare domain name. `operationId` is tag + method, so a bare tag collides with its client twin; `make gen-openapi` fails on a duplicate.

- **Request/response structs** (one per kind per file, unexported): `// @Request`, `// @Form`, `// @Query`, `// @Uri`, `// @Response <status> [list]`
- **Handler method**: `// @Summary <one line>` is required and becomes the permission description. `// @Description`, `// @Tag`, `// @Pagination` as needed.
- **Error codes a handler can return**: file-level `// @ErrorCode` above `var _ = []code.Code{...}`; the same in middleware files
- **`core/code/*.go` consts**: `// @Http <status>`, `// @Locale EN "<message>"` and `// @Locale TH "<message>"`; `core/code/locale_test.go` fails without either language
- **Middleware**: `// @Security BearerAuth` on the method, `// @Header` on header structs

## API naming and request/response shape

- Everything external (JSON, form, query, URI) is **snake_case**.
- JSON-body UUIDs are `uuid.UUID` / `*uuid.UUID` with `validate:"required,gouuid"` / `omitempty,gouuid`. URI and query params stay `string` + `uuid`.
- Updates use **PUT**, never PATCH, with partial semantics.
- Pagination: `page` + `page_size` (max 100). Sort: `sort_by` + `sort_direction` (`asc`/`desc`). Embed the shared structs in `src/handler/model`.
- Bind with `util/binder.ShouldBind*`, which also validates. Never bind raw via gin.
- Updates bind each field with `binder.JsonOpt(c, "key", request.Field)`, which detects presence by **JSON key** (absent = keep). The request field's type follows the column:
  - **NOT NULL** → `T`, giving `opt.Optional[T]`
  - **Nullable** → `*T`, giving `opt.Optional[*T]` (`null` clears it)
  - A sent field must pass its rules even when zero, and `null` is refused for a NOT NULL one. Text that may not be blank needs `min=1`.
  - Service `UpdateOneParam` types match the generated `modelx.XPatch{}` exactly. Never bridge `*T` to `T` with a helper.
- Informational text is `NOT NULL DEFAULT ''` and Go `string`; `""` is the one "empty". Keep NULL for optional refs, timestamps, numbers and a real "unknown vs blank".
- Errors: `code.X.Err().WithError(err).WithFields(validator.FieldError{Field: Table.Column.Name(), ...})` from service, `response.FromCode(c, codeErr)` in the handler.

## Schema design

- Primary keys default to `uuidv7()`; timestamps are `timestamptz`; tables are singular.
- Declare tables in `database/schema/<table>.pg.hcl`; functions, triggers and seeds are SQL under `database/schema/{function,trigger,seed}` and run at startup when `DB_APPLY_SCRIPT=true`.
- FK `on_delete`:
  - **CASCADE**: rows owned by the parent (`user_card → account`, `pack_card → pack`)
  - **NO_ACTION / RESTRICT**: references to shared content (`card → anime`, `user_card → card`, `account → role`). Deleting the parent must return a 409, not a 500.
  - **SET_NULL**: optional pointers (`pack → pack_pool`)

## go-jet result scanning

jet binds a column to a **named** struct's field as `<typename>.<column>`, and to an **anonymous** struct's as plain `<column>`.
- `SELECT Table.AllColumns` into `modelx.Foo` just works.
- Aggregates and custom results: scan into an **anonymous** struct with plain aliases, then map to the named type.
- Plain aliases into a named struct match nothing: **zero rows of data with a green build**.

## Code comments

Default to none. Add one only when the *why* is not obvious: a hidden constraint, an invariant, a workaround. Don't restate the code, and don't mention the current task or callers.

## Answering: label every topic

When a reply covers more than one topic, give each a short label (`1.`, `2.`) the user can quote back. Keep labels stable within a thread: "3" means the item labelled 3 in the last labelled reply.

## Reporting what you did

Sections and bullets, plain words.
- **Only report what you ran.** Never describe planned work in the past tense.
- **Lead with the file**: a path, migration name or table for every claim.
- **Say how it was verified**, and paste failures.
- **List what you did not do**: skipped scope, unstaged files, known-broken things.

## Branches

- `main` is the default branch and there is no staging branch. Work on a feature branch.
- Never commit to, merge into or push `main` unless the user asks for exactly that. Never force-push.

## Multi-step recipes

Project skills under [.claude/skills/](.claude/skills/):
- `local-add-resource`: full CRUD scaffold, schema to router
- `local-add-permissioned-route`: one admin route with its permission
- `local-add-error-code`: typed error code
- `local-add-scheduler-job`: recurring background job
- `local-verify-openapi`: audit the generated spec before committing handler or route changes
- `local-update-mcp`: keep `/mcp` in step after an admin route change
- `stage`: stage only the current change and write its commit message
- `stage-all`: stage the whole tree and write its commit message
- `ship`: commit finished work, one commit per piece, and push the feature branch
