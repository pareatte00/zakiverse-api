---
name: local-add-resource
description: Scaffold a new REST resource end-to-end (table → CRUD admin/client endpoints) across schema, repository, service, handler, router and codegen. Use for "add a new resource", "scaffold X endpoints", "create CRUD for <entity>".
---

# Add a new REST resource

1. **Schema**: write `database/schema/<entity>.pg.hcl` (conventions in CLAUDE.md § Schema design). Ask the user to run `make migrate`; don't run it for them. A table with an `updated_at` column gets its update trigger automatically at startup.

2. **Core codegen**: `make gen-core`. The table is now `modelx.<Entity>` and `modelx.<Entity>Patch`. Methods on it go in `database/model/<entity>.go`, not `base.go`.

3. **Repository**: `src/repository/<entity>/`, one file per operation, jet DSL only. Register it in `src/repository/repository.go` in **three** places: the struct, `New` and `Tx`. Missing `Tx` panics only when a transaction runs.

4. **Service**: `src/service/<entity>/` with `Service` + `Dependency` and one file per operation. Register in `src/service/service.go`.
   - Multi-table writes go inside `repo.TxFuncCode`.
   - Map unique and foreign-key errors with `pgerror` to a typed code, on delete too.

5. **Handler**: `src/handler/admin/<entity>/` and/or `src/handler/client/<entity>/`, one file per endpoint, annotated per CLAUDE.md. Shared response shapes go in `src/handler/model/<entity>.go`.

6. **Router**: `src/router/<entity>.go`, registered in `src/router/router.go`. Client group: `AuthFirebase`. Admin group: `AuthFirebase` + `EnforcePermission`.

7. **API codegen**: `make gen-api`, then check the routes appear in `docs/openapi.json` and `routes.gen.go`.

8. **Verify**: `go build ./... && go vet ./... && go test ./...`, then call create, list, update with `{}`, update with `null` on a nullable field, a duplicate, and delete while referenced. None may answer 500.

9. **Admin MCP**: run `local-update-mcp`.

10. **Frontend**: add `src/lib/api/db/api.<entity>.ts` in `zakiverse-gg` when the app needs it.

## Reference patterns

- Plain CRUD, all layers: `card_tag`
- Relations and nested writes: `card`, `pack`
- Three-state updates: [src/handler/admin/pack_pool/update_one.go](../../../src/handler/admin/pack_pool/update_one.go)
