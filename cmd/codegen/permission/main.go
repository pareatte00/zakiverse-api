// Codegen for route-based permissions. AST-walks src/router/*.go for gin
// routes behind EnforcePermission, filters to /v1/admin/* and /docs* paths, and
// emits core/permission/routes.gen.go (KnownRoutes for boot sync).
package main

import (
	"fmt"
	"log"
	"path/filepath"
	"sort"
	"strings"

	"github.com/zakiverse/zakiverse-api/cmd/codegen"
)

const (
	routerRoot = "src/router"
	goOutput   = "core/permission/routes.gen.go"
)

// Per-router-file mount-prefix override. router.go mounts everything else
// under /v1; docs.go is mounted at the root engine.
var fileMountPrefix = map[string]string{
	"docs.go": "",
}

const defaultMountPrefix = "/v1"

func main() {
	root := "."
	summaries := newSummaryResolver(codegen.ReadModuleName(), root)
	files := discoverRouterFiles(filepath.Join(root, routerRoot))

	var routes []Route
	for _, f := range files {
		mount := defaultMountPrefix
		if p, ok := fileMountPrefix[filepath.Base(f)]; ok {
			mount = p
		}
		for _, r := range parseRouterFile(f, summaries) {
			r.Path = joinPath(mount, r.Path)
			if !r.Permissioned || !isPermissionedPath(r.Path) {
				continue
			}
			routes = append(routes, r)
		}
	}

	sort.Slice(routes, func(i, j int) bool {
		if routes[i].Path != routes[j].Path {
			return routes[i].Path < routes[j].Path
		}
		return routes[i].Method < routes[j].Method
	})

	if err := writeGo(filepath.Join(root, goOutput), routes); err != nil {
		log.Fatalf("write go: %v", err)
	}
	fmt.Printf("permission: wrote %d routes to %s\n", len(routes), goOutput)
}

// isPermissionedPath is the final path allowlist for routes already known to
// be behind EnforcePermission. Admin API and the docs UI are permissioned;
// everything else stays AuthFirebase-only or fully public.
func isPermissionedPath(path string) bool {
	return strings.HasPrefix(path, "/v1/admin/") ||
		strings.HasPrefix(path, "/v1/admin") || // bare /v1/admin in case
		path == "/docs" ||
		strings.HasPrefix(path, "/docs/")
}

func joinPath(a, b string) string {
	a = strings.TrimSuffix(a, "/")
	if !strings.HasPrefix(a, "/") && a != "" {
		a = "/" + a
	}
	b = strings.TrimPrefix(b, "/")
	if a == "" {
		return "/" + b
	}
	if b == "" {
		return a
	}
	return a + "/" + b
}
