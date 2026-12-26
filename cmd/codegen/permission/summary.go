package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
)

// parseImports maps a router file's local import name → full import path.
func parseImports(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		name := path[strings.LastIndex(path, "/")+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		out[name] = path
	}
	return out
}

// resolveHandlerRef turns a `handlerVar.Method` route argument into the
// handler's (import path, method name). Returns empty strings when the
// expression isn't a recognizable handler reference.
func resolveHandlerRef(expr ast.Expr, handlerVars, imports map[string]string) (string, string) {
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
	if path, ok := imports[x.Name]; ok {
		return path, sel.Sel.Name
	}
	return "", ""
}

// summaryResolver looks up a handler method's `// @Summary` doc comment, used
// as the permission's description. Packages are parsed once and cached.
type summaryResolver struct {
	module string
	root   string
	cache  map[string]map[string]string // import path → method name → summary
}

func newSummaryResolver(module, root string) *summaryResolver {
	return &summaryResolver{module: module, root: root, cache: map[string]map[string]string{}}
}

func (s *summaryResolver) summary(pkgPath, method string) string {
	if pkgPath == "" || method == "" {
		return ""
	}
	methods, ok := s.cache[pkgPath]
	if !ok {
		methods = s.loadPkg(pkgPath)
		s.cache[pkgPath] = methods
	}
	return methods[method]
}

func (s *summaryResolver) loadPkg(pkgPath string) map[string]string {
	out := map[string]string{}
	rel := strings.TrimPrefix(pkgPath, s.module)
	rel = strings.TrimPrefix(rel, "/")
	dir := filepath.Join(s.root, rel)
	matches, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return out
	}
	fset := token.NewFileSet()
	for _, m := range matches {
		f, err := parser.ParseFile(fset, m, nil, parser.ParseComments)
		if err != nil {
			continue
		}
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Doc == nil {
				continue
			}
			for _, c := range fd.Doc.List {
				text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
				if strings.HasPrefix(text, "@Summary ") {
					out[fd.Name.Name] = strings.TrimSpace(strings.TrimPrefix(text, "@Summary "))
				}
			}
		}
	}
	return out
}
