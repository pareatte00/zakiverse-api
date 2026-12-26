package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"path/filepath"
	"strings"
)

// Route is the per-route info extracted from a router file.
type Route struct {
	Method             string
	Path               string
	SupportsOwnerScope bool
	Description        string
	Permissioned       bool
}

type groupState struct {
	prefix       string
	permissioned bool
}

type walker struct {
	groups      map[string]*groupState
	fset        *token.FileSet
	cmtMap      ast.CommentMap
	imports     map[string]string // local import name → import path
	handlerVars map[string]string // handler var → handler pkg import path
	summaries   *summaryResolver
	routes      []Route
}

func parseRouterFile(path string, summaries *summaryResolver) []Route {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		log.Fatalf("parse %s: %v", path, err)
	}
	imports := parseImports(f)

	var all []Route
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv != nil || !looksLikeRouterFunc(fd) {
			continue
		}
		w := &walker{
			groups: map[string]*groupState{
				fd.Type.Params.List[0].Names[0].Name: {prefix: ""},
			},
			fset:        fset,
			cmtMap:      ast.NewCommentMap(fset, fd, f.Comments),
			imports:     imports,
			handlerVars: map[string]string{},
			summaries:   summaries,
		}
		w.walkBlock(fd.Body)
		all = append(all, w.routes...)
	}
	return all
}

func looksLikeRouterFunc(fd *ast.FuncDecl) bool {
	if fd.Type.Params == nil || len(fd.Type.Params.List) == 0 {
		return false
	}
	first := fd.Type.Params.List[0]
	switch t := first.Type.(type) {
	case *ast.StarExpr:
		sel, ok := t.X.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok {
			return false
		}
		return pkg.Name == "gin" &&
			(sel.Sel.Name == "RouterGroup" || sel.Sel.Name == "Engine") &&
			len(first.Names) > 0
	case *ast.SelectorExpr:
		// gin.IRouter interface form
		pkg, ok := t.X.(*ast.Ident)
		return ok && pkg.Name == "gin" && t.Sel.Name == "IRouter" && len(first.Names) > 0
	}
	return false
}

func (w *walker) walkBlock(block *ast.BlockStmt) {
	if block == nil {
		return
	}
	for _, stmt := range block.List {
		w.walkStmt(stmt)
	}
}

func (w *walker) walkStmt(stmt ast.Stmt) {
	switch s := stmt.(type) {
	case *ast.AssignStmt:
		w.handleAssign(s)
	case *ast.ExprStmt:
		if call, ok := s.X.(*ast.CallExpr); ok {
			w.handleCall(call, s)
		}
	case *ast.BlockStmt:
		w.walkBlock(s)
	case *ast.IfStmt:
		w.walkBlock(s.Body)
	}
}

func (w *walker) handleAssign(s *ast.AssignStmt) {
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
	switch sel.Sel.Name {
	case "Group":
		parent := w.groups[identName(sel.X)]
		if parent == nil {
			return
		}
		var subpath string
		if len(call.Args) >= 1 {
			subpath = stringLit(call.Args[0])
		}
		w.groups[ident.Name] = &groupState{
			prefix:       joinPath(parent.prefix, subpath),
			permissioned: parent.permissioned || hasEnforcePermission(call.Args[1:]),
		}
	case "New":
		// `handler := pkg.New(...)` — remember the var's handler package so
		// route handler refs (handler.Method) resolve to a source file.
		if pkgIdent, ok := sel.X.(*ast.Ident); ok {
			w.handlerVars[ident.Name] = w.imports[pkgIdent.Name]
		}
	}
}

func (w *walker) handleCall(call *ast.CallExpr, stmt ast.Stmt) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}
	g := w.groups[identName(sel.X)]
	if g == nil {
		return
	}
	if sel.Sel.Name == "Use" {
		if hasEnforcePermission(call.Args) {
			g.permissioned = true
		}
		return
	}
	method := strings.ToUpper(sel.Sel.Name)
	switch method {
	case "GET", "POST", "PUT", "DELETE", "PATCH":
	default:
		return
	}
	if len(call.Args) < 2 {
		return
	}
	subpath := stringLit(call.Args[0])

	// The description is the handler method's // @Summary doc comment, the
	// same text the OpenAPI codegen surfaces — kept in sync automatically.
	pkgPath, methodName := resolveHandlerRef(call.Args[len(call.Args)-1], w.handlerVars, w.imports)

	r := Route{
		Method:       method,
		Path:         joinPath(g.prefix, subpath),
		Description:  w.summaries.summary(pkgPath, methodName),
		Permissioned: g.permissioned || hasEnforcePermission(call.Args[1:len(call.Args)-1]),
	}
	// @OwnerScope annotation on a leading comment marks the route as
	// owner-scopable; admin UI surfaces the bypass toggle for such routes.
	for _, cg := range w.cmtMap[stmt] {
		for _, c := range cg.List {
			if strings.Contains(c.Text, "@OwnerScope") {
				r.SupportsOwnerScope = true
				break
			}
		}
	}
	w.routes = append(w.routes, r)
}

func hasEnforcePermission(args []ast.Expr) bool {
	for _, a := range args {
		sel, ok := a.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		if sel.Sel.Name == "EnforcePermission" {
			return true
		}
	}
	return false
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
