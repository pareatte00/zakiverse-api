package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"path/filepath"
	"strings"
)

// validateTagRequiresValue reports whether the validate tag declares the
// field as required (top-level `required` rule, not `required_if` / `required_with`).
func validateTagRequiresValue(tag string) bool {
	for _, rule := range strings.Split(tag, ",") {
		if strings.TrimSpace(rule) == "required" {
			return true
		}
	}
	return false
}

// middlewareInfo holds what each middleware function contributes to the
// OpenAPI spec on routes that use it.
type middlewareInfo struct {
	CodeNames  []string    // e.g. ["AuthInvalidToken", "AuthSessionExpired"]
	Security   string      // optional; e.g. "BearerAuth"
	Parameters []Parameter // request parameters declared via @Parameter
}

// middlewareRegistry maps middleware method name → its declared contract.
type middlewareRegistry struct {
	byName map[string]*middlewareInfo
}

func loadMiddlewareRegistry(dir string) *middlewareRegistry {
	reg := &middlewareRegistry{byName: map[string]*middlewareInfo{}}
	matches, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, path := range matches {
		base := filepath.Base(path)
		if base == "middleware.go" || strings.HasSuffix(path, "_test.go") {
			continue
		}
		reg.loadFile(path)
	}
	return reg
}

func (r *middlewareRegistry) loadFile(path string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		log.Fatalf("parse %s: %v", path, err)
	}

	// File-level: any struct annotated `// @Header` contributes Parameters
	// derived from its `header:"..."` field tags to every middleware function
	// in the same file.
	fileParams := extractStructParameters(f)

	// File-level: any `@ErrorCode`-annotated `var _ = []code.Code{...}` applies
	// to every middleware function declared in the same file.
	var codeNames []string
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		doc := gen.Doc
		if doc == nil && len(gen.Specs) == 1 {
			if vs, ok := gen.Specs[0].(*ast.ValueSpec); ok {
				doc = vs.Doc
			}
		}
		if doc == nil || !hasAnnotation(doc, "@ErrorCode") {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Values) == 0 {
				continue
			}
			composite, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			for _, elt := range composite.Elts {
				if sel, ok := elt.(*ast.SelectorExpr); ok {
					codeNames = append(codeNames, sel.Sel.Name)
				}
			}
		}
	}

	// For each method on *Middleware in this file, attach the file-level codes
	// plus any function-doc `@Security X` annotation.
	for _, decl := range f.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || len(fd.Recv.List) != 1 {
			continue
		}
		// Receiver must be *Middleware
		star, ok := fd.Recv.List[0].Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		ident, ok := star.X.(*ast.Ident)
		if !ok || ident.Name != "Middleware" {
			continue
		}
		info := &middlewareInfo{CodeNames: codeNames, Parameters: fileParams}
		if fd.Doc != nil {
			for _, c := range fd.Doc.List {
				text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
				if rest, ok := strings.CutPrefix(text, "@Security "); ok {
					info.Security = strings.TrimSpace(rest)
				}
			}
		}
		r.byName[fd.Name.Name] = info
	}
}

// extractStructParameters scans a file's type declarations for structs
// annotated with `// @Header` and returns OpenAPI Parameters derived from
// each field's `header:"..."` tag.
//
//   - parameter name comes from the header tag
//   - required comes from a top-level `required` rule in the validate tag
//   - type comes from the Go field type (string/int/bool/float)
//   - description is the field's preceding doc comment (if any)
//
// Example:
//
//	// @Header
//	type getLocaleHeader struct {
//	    // Response language (defaults to en)
//	    Locale string `header:"X-Locale"`
//	}
func extractStructParameters(f *ast.File) []Parameter {
	var out []Parameter
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			doc := ts.Doc
			if doc == nil && len(gen.Specs) == 1 {
				doc = gen.Doc
			}
			if doc == nil || !hasAnnotation(doc, "@Header") {
				continue
			}
			for _, field := range st.Fields.List {
				name := structTag(field, "header")
				if name == "" {
					continue
				}
				if i := strings.Index(name, ","); i != -1 {
					name = name[:i]
				}
				typ := "string"
				if id, ok := field.Type.(*ast.Ident); ok {
					if s := primitiveSchema(id.Name); s != nil && s.Type != "" {
						typ = s.Type
					}
				}
				out = append(out, Parameter{
					Name:        name,
					In:          "header",
					Required:    validateTagRequiresValue(structTag(field, "validate")),
					Description: fieldDoc(field),
					Schema:      &Schema{Type: typ},
				})
			}
		}
	}
	return out
}

// statusDescription returns a generic HTTP-status description used when
// emitting an error response. Specific error codes are attached separately.
func statusDescription(status string) string {
	switch status {
	case "400":
		return "Bad request"
	case "401":
		return "Unauthorized"
	case "403":
		return "Forbidden"
	case "404":
		return "Not found"
	case "409":
		return "Conflict"
	case "500":
		return "Internal server error"
	}
	return "Error"
}
