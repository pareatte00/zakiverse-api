package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"path/filepath"
	"strings"
)

type routeInfo struct {
	Method        string
	Path          string
	GroupPrefix   string // path contributed by Group() calls, excluding the inline path arg
	Middlewares   []string
	Permission    string // name of role.<Group> passed to RequireAnyRole(...)
	HandlerPkg    string
	HandlerMethod string
}

type groupState struct {
	prefix     string
	middleware []string
	permission string
}

type routerWalker struct {
	imports     map[string]string
	groups      map[string]*groupState
	handlerVars map[string]string // varName → import path of pkg created via pkg.New(...)
	routes      []routeInfo
}

func parseRouterFile(path, module, root string) []routeInfo {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		log.Fatalf("parse %s: %v", path, err)
	}
	imports := parseImports(f)

	var routes []routeInfo
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv != nil {
			continue
		}
		if !looksLikeRouterFunc(fd) {
			continue
		}
		w := &routerWalker{
			imports:     imports,
			handlerVars: map[string]string{},
			groups: map[string]*groupState{
				fd.Type.Params.List[0].Names[0].Name: {prefix: "", middleware: nil},
			},
		}
		w.walkBlock(fd.Body)
		routes = append(routes, w.routes...)
	}
	_ = module
	_ = root
	return routes
}

func looksLikeRouterFunc(fd *ast.FuncDecl) bool {
	if fd.Type.Params == nil || len(fd.Type.Params.List) == 0 {
		return false
	}
	first := fd.Type.Params.List[0]
	star, ok := first.Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return pkg.Name == "gin" && sel.Sel.Name == "RouterGroup" && len(first.Names) > 0
}

func (w *routerWalker) walkBlock(block *ast.BlockStmt) {
	if block == nil {
		return
	}
	for _, stmt := range block.List {
		w.walkStmt(stmt)
	}
}

func (w *routerWalker) walkStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		w.handleAssign(s)
	case *ast.ExprStmt:
		if call, ok := s.X.(*ast.CallExpr); ok {
			w.handleCall(call)
		}
	case *ast.BlockStmt:
		w.walkBlock(s)
	case *ast.IfStmt:
		w.walkBlock(s.Body)
		if s.Else != nil {
			w.walkStmt(s.Else)
		}
	}
}

func (w *routerWalker) handleAssign(s *ast.AssignStmt) {
	if len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return
	}
	ident, ok := s.Lhs[0].(*ast.Ident)
	if !ok {
		return
	}
	call, ok := s.Rhs[0].(*ast.CallExpr)
	if !ok {
		return
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	// `varName := parent.Group("path", mws...)`
	if sel.Sel.Name == "Group" {
		parentName := identName(sel.X)
		parent := w.groups[parentName]
		if parent == nil {
			return
		}
		var subpath string
		if len(call.Args) >= 1 {
			subpath = stringLit(call.Args[0])
		}
		mws := extractMiddlewareNames(call.Args[1:])
		perm := extractPermission(call.Args[1:])
		if perm == "" {
			perm = parent.permission
		}
		w.groups[ident.Name] = &groupState{
			prefix:     joinPath(parent.prefix, subpath),
			middleware: append(append([]string{}, parent.middleware...), mws...),
			permission: perm,
		}
		return
	}
	// `handler := pkg.New(...)`
	if sel.Sel.Name == "New" {
		pkgIdent, ok := sel.X.(*ast.Ident)
		if !ok {
			return
		}
		w.handlerVars[ident.Name] = w.imports[pkgIdent.Name]
		return
	}
}

func (w *routerWalker) handleCall(call *ast.CallExpr) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	groupName := identName(sel.X)
	g := w.groups[groupName]
	if g == nil {
		return
	}
	// `g.Use(mws...)`
	if sel.Sel.Name == "Use" {
		mws := extractMiddlewareNames(call.Args)
		g.middleware = append(g.middleware, mws...)
		if p := extractPermission(call.Args); p != "" {
			g.permission = p
		}
		return
	}
	// `g.METHOD("path", mws..., handler.Method)`
	method := strings.ToLower(sel.Sel.Name)
	switch method {
	case "get", "post", "put", "delete", "patch":
	default:
		return
	}
	if len(call.Args) < 2 {
		return
	}
	subpath := stringLit(call.Args[0])
	last := call.Args[len(call.Args)-1]
	mws := extractMiddlewareNames(call.Args[1 : len(call.Args)-1])
	perm := extractPermission(call.Args[1 : len(call.Args)-1])
	if perm == "" {
		perm = g.permission
	}
	pkgPath, methodName := resolveHandlerRef(last, w.handlerVars, w.imports)
	if pkgPath == "" || methodName == "" {
		return
	}
	fullPath := joinPath(g.prefix, subpath)
	// Route-based: emit "METHOD:path" so the openapi x-permission field is
	// the actual key checked by the resolver. Empty string when the route is
	// not permission-gated.
	if perm == "EnforcePermission" {
		perm = strings.ToUpper(method) + ":" + fullPath
	}
	w.routes = append(w.routes, routeInfo{
		Method:        strings.ToUpper(method),
		Path:          fullPath,
		GroupPrefix:   g.prefix,
		Middlewares:   append(append([]string{}, g.middleware...), mws...),
		Permission:    perm,
		HandlerPkg:    pkgPath,
		HandlerMethod: methodName,
	})
}

// extractPermission returns a non-empty sentinel when the args list contains
// the EnforcePermission middleware reference. Route-based keys are derived
// from method + path at the call site; this function only signals "permission
// applies to this group/route".
func extractPermission(args []ast.Expr) string {
	for _, a := range args {
		sel, ok := a.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		if sel.Sel.Name == "EnforcePermission" {
			return "EnforcePermission"
		}
	}
	return ""
}

func resolveHandlerRef(expr ast.Expr, handlerVars map[string]string, imports map[string]string) (string, string) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}
	x, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", ""
	}
	if pkg, ok := handlerVars[x.Name]; ok && pkg != "" {
		return pkg, sel.Sel.Name
	}
	// fallback: pkg.Method directly (rare)
	if path, ok := imports[x.Name]; ok {
		return path, sel.Sel.Name
	}
	return "", ""
}

func extractMiddlewareNames(args []ast.Expr) []string {
	var out []string
	for _, a := range args {
		if name := middlewareName(a); name != "" {
			out = append(out, name)
		}
	}
	return out
}

// middlewareName picks `Name` out of `d.Middleware.Name` or similar selector chains.
func middlewareName(expr ast.Expr) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	return sel.Sel.Name
}

func identName(expr ast.Expr) string {
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func stringLit(expr ast.Expr) string {
	lit, ok := expr.(*ast.BasicLit)
	if !ok {
		return ""
	}
	return strings.Trim(lit.Value, `"`)
}

func joinPath(a, b string) string {
	a = strings.TrimSuffix(a, "/")
	b = strings.TrimPrefix(b, "/")
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + "/" + b
}

// pathToOpenAPI converts Gin's `:id` to OpenAPI's `{id}`.
func pathToOpenAPI(p string) string {
	parts := strings.Split(p, "/")
	for i, part := range parts {
		if after, ok := strings.CutPrefix(part, ":"); ok {
			parts[i] = "{" + after + "}"
		}
	}
	out := strings.Join(parts, "/")
	if !strings.HasPrefix(out, "/") {
		out = "/" + out
	}
	return out
}

// parseGlobalMiddlewares scans router.go for engine-level `Use(...)` calls
// (e.g. `router.Use(d.Middleware.Trace, d.Middleware.GetLocale)`) and returns
// the middleware method names found. These apply to every route and so are
// prepended onto each routeInfo's Middlewares list before codegen.
//
// Per-group `r.Use(...)` and Group(path, mws...) calls in the per-feature
// router files are already captured by parseRouterFile's walker, so we
// deliberately only scan router.go here.
func parseGlobalMiddlewares(path string) []string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		log.Fatalf("parse %s: %v", path, err)
	}
	var out []string
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Use" {
				return true
			}
			out = append(out, extractMiddlewareNames(call.Args)...)
			return true
		})
	}
	return out
}

func discoverRouterFiles(dir string) []string {
	matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		log.Fatalf("glob %s: %v", dir, err)
	}
	var out []string
	for _, m := range matches {
		base := filepath.Base(m)
		if base == "router.go" || base == "default.go" {
			continue
		}
		out = append(out, m)
	}
	return out
}
