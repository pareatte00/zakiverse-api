---
name: local-verify-openapi
description: Audit that the OpenAPI codegen is correctly applied (annotations present, spec current, every $ref resolves). Use after touching handlers, routers, middleware or core/code, before committing them, or for "check the openapi" / "verify the spec".
---

# Verify OpenAPI codegen

1. **Regenerate**; must exit 0. An error names the file and annotation; fix that source, never `docs/openapi.json`:
   ```bash
   make gen-api
   ```
   Skim the output for `skipping <METHOD> <path>`: that route is missing from the spec.

2. **Drift**: `git diff --stat docs/openapi.json core/permission/routes.gen.go`. Anything listed was stale and belongs in the commit. If `git diff --ignore-cr-at-eol --stat` prints nothing for a file, it is only line endings.

3. **Paths, types and refs**:
   ```bash
   node -e "
   const s=require('./docs/openapi.json'), t=JSON.stringify(s), have=new Set(Object.keys(s.components.schemas));
   const paths=Object.keys(s.paths), bad=paths.filter(p=>!/^\/(v1|health|docs)/.test(p));
   const miss=new Set([...t.matchAll(/#\/components\/schemas\/([A-Za-z0-9_]+)/g)].map(m=>m[1]).filter(n=>!have.has(n)));
   console.log(paths.length+' paths; bad paths:',bad,'dangling refs:',[...miss],'unresolved types:',(t.match(/unresolved: /g)||[]).length);
   "
   ```
   Everything after the path count must be empty or 0.

4. **Eyeball the changed operations**: right body, params and response, and the error codes the service really returns.

5. **Admin MCP**: if an admin route changed, run `local-update-mcp`.

The annotation contract is in CLAUDE.md. Generator: [cmd/codegen/openapi/](../../../cmd/codegen/openapi/).
