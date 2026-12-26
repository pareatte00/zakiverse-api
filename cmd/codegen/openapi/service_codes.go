package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"log"
)

// serviceFieldResolver maps a Service struct field name (e.g. "Account") to
// the import path of the package where that subservice's methods live
// (e.g. "github.com/.../src/service/account"). Built by parsing
// src/service/service.go.
type serviceFieldResolver struct {
	fieldToPkg map[string]string
}

func loadServiceFieldResolver(serviceFile string) *serviceFieldResolver {
	res := &serviceFieldResolver{fieldToPkg: map[string]string{}}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, serviceFile, nil, parser.ParseComments)
	if err != nil {
		log.Printf("openapi: service resolver: %v (auto-detect disabled)", err)
		return res
	}
	imports := parseImports(f)

	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok || ts.Name.Name != "Service" {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			for _, field := range st.Fields.List {
				if len(field.Names) == 0 {
					continue
				}
				star, ok := field.Type.(*ast.StarExpr)
				if !ok {
					continue
				}
				sel, ok := star.X.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				pkgIdent, ok := sel.X.(*ast.Ident)
				if !ok {
					continue
				}
				pkgPath := imports[pkgIdent.Name]
				if pkgPath == "" {
					continue
				}
				for _, name := range field.Names {
					res.fieldToPkg[name.Name] = pkgPath
				}
			}
		}
	}
	return res
}

// serviceCodeCache memoizes the codes a service method can return so we
// don't re-walk it. The cache is also seeded with an empty slice as we
// start walking, breaking any accidental cycle.
type serviceCodeCache struct {
	byKey map[string][]string
}

func newServiceCodeCache() *serviceCodeCache {
	return &serviceCodeCache{byKey: map[string][]string{}}
}

func (c *serviceCodeCache) walk(reg *typeRegistry, pkgPath, methodName string) []string {
	key := pkgPath + "::" + methodName
	if cached, ok := c.byKey[key]; ok {
		return cached
	}
	c.byKey[key] = nil // short-circuit for cycles before recursion below

	fd, _ := reg.findHandlerMethod(pkgPath, methodName)
	if fd == nil || fd.Body == nil {
		return nil
	}

	receiverName := serviceReceiverName(fd)
	var codes []string
	seen := map[string]bool{}
	addCode := func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		codes = append(codes, name)
	}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			addCode(extractCodeName(node))

			if method := extractSameServiceCall(node, receiverName); method != "" {
				for _, name := range c.walk(reg, pkgPath, method) {
					addCode(name)
				}
			}
		case *ast.ReturnStmt:
			for _, result := range node.Results {
				addCode(extractCodeValueName(result))
			}
		}
		return true
	})

	c.byKey[key] = codes
	return codes
}

func serviceReceiverName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 || len(fd.Recv.List[0].Names) == 0 {
		return ""
	}
	return fd.Recv.List[0].Names[0].Name
}

// extractSameServiceCall recognizes direct calls on the current service
// receiver, e.g. `s.AuthSessionUnavailable(...)`. It intentionally ignores
// nested selectors such as `s.repository.Account.CreateOne(...)` and calls on
// model/repository/outbound values.
func extractSameServiceCall(call *ast.CallExpr, receiverName string) string {
	if receiverName == "" {
		return ""
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	rcv, ok := sel.X.(*ast.Ident)
	if !ok || rcv.Name != receiverName {
		return ""
	}
	return sel.Sel.Name
}

// extractCodeName recognizes `code.<Name>.Err()` (with or without further
// chained calls like .WithError(...)) and returns the <Name>. Returns "" for
// anything else — including variable references (`return X, codeErr`) and
// direct same-service helpers.
func extractCodeName(call *ast.CallExpr) string {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Err" {
		return ""
	}
	inner, ok := sel.X.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkg, ok := inner.X.(*ast.Ident)
	if !ok || pkg.Name != "code" {
		return ""
	}
	return inner.Sel.Name
}

// extractCodeValueName recognizes direct `code.<Name>` values returned by
// same-service helpers that produce code.Code instead of code.I.
func extractCodeValueName(expr ast.Expr) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "code" {
		return ""
	}
	return sel.Sel.Name
}

// serviceCall is one (servicePkg, serviceMethod) pair extracted from a
// handler body via the h.service.X.Y(...) or m.service.X.Y(...) pattern.
type serviceCall struct {
	Pkg    string
	Method string
}

func extractServiceCallsFromHandler(body *ast.BlockStmt, resolver *serviceFieldResolver) []serviceCall {
	var calls []serviceCall
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		methodName := sel.Sel.Name
		outer, ok := sel.X.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		fieldName := outer.Sel.Name
		inner, ok := outer.X.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if inner.Sel.Name != "service" {
			return true
		}
		rcv, ok := inner.X.(*ast.Ident)
		if !ok {
			return true
		}
		if rcv.Name != "h" && rcv.Name != "m" {
			return true
		}
		pkg := resolver.fieldToPkg[fieldName]
		if pkg == "" {
			return true
		}
		calls = append(calls, serviceCall{Pkg: pkg, Method: methodName})
		return true
	})
	return calls
}

// autoDetectErrorCodes walks a handler's service calls and returns the union
// of all code names possibly returned by those service methods.
func autoDetectErrorCodes(reg *typeRegistry, handlerPkg, handlerMethod string, resolver *serviceFieldResolver, cache *serviceCodeCache) []string {
	fd, _ := reg.findHandlerMethod(handlerPkg, handlerMethod)
	if fd == nil || fd.Body == nil {
		return nil
	}
	calls := extractServiceCallsFromHandler(fd.Body, resolver)

	seen := map[string]bool{}
	var out []string
	for _, c := range calls {
		for _, name := range cache.walk(reg, c.Pkg, c.Method) {
			if !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	return out
}
