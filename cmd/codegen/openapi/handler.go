package main

import (
	"go/ast"
	"go/token"
	"strings"
)

type handlerInfo struct {
	Summary                  string
	Description              string
	Tag                      string
	BinaryRequestDeclared    bool
	BinaryRequestContentType string
	BinaryRequestCount       int
	Bindings                 []bindingInfo
	Response                 responseInfo
}

type bindingInfo struct {
	Kind       string // "json" | "form" | "query" | "uri" | "header"
	StructName string
	StructDef  *structDef
}

type responseInfo struct {
	StatusExpr    string
	IsList        bool
	StructName    string
	StructDef     *structDef
	HasPayload    bool
	HasPagination bool
}

func (r *typeRegistry) findHandlerMethod(pkgPath, methodName string) (*ast.FuncDecl, *parsedFile) {
	for _, pf := range r.files[pkgPath] {
		for _, decl := range pf.file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Name.Name != methodName {
				continue
			}
			return fd, pf
		}
	}
	return nil, nil
}

func (r *typeRegistry) extractHandlerInfo(pkgPath, methodName string) *handlerInfo {
	fd, pf := r.findHandlerMethod(pkgPath, methodName)
	if fd == nil {
		return nil
	}
	info := &handlerInfo{}

	if fd.Doc != nil {
		r.parseHandlerDoc(fd.Doc, info)
	}
	r.extractFromAnnotations(pf, info)
	return info
}

// extractFromAnnotations finds structs in the same file as the handler that
// are tagged with `// @Request`, `// @Form`, `// @Query`, `// @Uri`, `// @Header`, or
// `// @Response NNN [list]` doc comments and populates the handlerInfo.
func (r *typeRegistry) extractFromAnnotations(pf *parsedFile, info *handlerInfo) {
	if pf == nil {
		return
	}
	for _, decl := range pf.file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			doc := ts.Doc
			if doc == nil && len(gen.Specs) == 1 {
				doc = gen.Doc
			}
			if doc == nil {
				continue
			}
			def := r.lookupInPkg(pf.pkgPath, ts.Name.Name)
			if def == nil {
				continue
			}
			for _, c := range doc.List {
				text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
				if kind := annotationBinderKind(text); kind != "" {
					if kind == "infer" {
						kind = r.inferBinderKind(def)
					}
					info.Bindings = append(info.Bindings, bindingInfo{
						Kind:       kind,
						StructName: ts.Name.Name,
						StructDef:  def,
					})
				}
				if strings.HasPrefix(text, "@Response") {
					rest := strings.TrimSpace(strings.TrimPrefix(text, "@Response"))
					parts := strings.Fields(rest)
					if len(parts) == 0 {
						continue
					}
					info.Response.HasPayload = true
					info.Response.StatusExpr = "literal:" + parts[0]
					info.Response.StructName = ts.Name.Name
					for _, p := range parts[1:] {
						if p == "list" {
							info.Response.IsList = true
						}
					}
					// Named slice types act as a list wrapper: resolve the element
					// as the actual response struct, mark IsList.
					if def.IsSlice() {
						if elt := r.resolveStructDef(def.sliceElt, def.imports, def.pkgPath); elt != nil {
							info.Response.IsList = true
							info.Response.StructDef = elt
						} else {
							// primitive-element slice: its component is already the array
							info.Response.StructDef = def
						}
					} else {
						info.Response.StructDef = def
					}
				}
				if text == "@Pagination" || strings.HasPrefix(text, "@Pagination ") {
					info.Response.HasPagination = true
				}
			}
		}
	}
}

// annotationBinderKind returns the binder kind ("json"/"form"/"query"/"uri"/"header") for a
// struct's doc-comment annotation. `@Request` returns "infer" so the caller
// can derive kind from field tags; `@Form`/`@Query`/`@Uri`/`@Header` are explicit.
func annotationBinderKind(text string) string {
	switch {
	case text == "@Request" || strings.HasPrefix(text, "@Request "):
		return "infer"
	case text == "@Form" || strings.HasPrefix(text, "@Form "):
		return "form"
	case text == "@Query" || strings.HasPrefix(text, "@Query "):
		return "query"
	case text == "@Uri" || strings.HasPrefix(text, "@Uri "):
		return "uri"
	case text == "@Header" || strings.HasPrefix(text, "@Header "):
		return "header"
	}
	return ""
}

// inferBinderKind picks "form" / "uri" / "json" based on the first field tag
// found on the struct, recursing into embedded structs as needed.
func (r *typeRegistry) inferBinderKind(def *structDef) string {
	if def.IsSlice() {
		return "json"
	}
	for _, field := range def.node.Fields.List {
		if len(field.Names) == 0 {
			if embedded := r.resolveStructDef(field.Type, def.imports, def.pkgPath); embedded != nil {
				if kind := r.inferBinderKind(embedded); kind != "" {
					return kind
				}
			}
			continue
		}
		if structTag(field, "form") != "" {
			return "form"
		}
		if structTag(field, "uri") != "" {
			return "uri"
		}
		if structTag(field, "json") != "" {
			return "json"
		}
	}
	return "json"
}

// parseHandlerDoc reads doc comments above a handler function for
// @Summary, @Description, @Tag, @BinaryRequest, and `@Response NNN`
// (empty payload only).
//
// Function-level `@Response NNN` is for handlers that return no payload
// (e.g. logout, delete). For typed responses, declare a wrapper struct
// (or named slice type) with `// @Response NNN` on it instead — that
// keeps the type that's actually `WithPayload`-ed in sync with the spec.
func (r *typeRegistry) parseHandlerDoc(group *ast.CommentGroup, info *handlerInfo) {
	var descLines []string
	for _, c := range group.List {
		text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
		switch {
		case strings.HasPrefix(text, "@Summary "):
			info.Summary = strings.TrimSpace(strings.TrimPrefix(text, "@Summary "))
		case strings.HasPrefix(text, "@Description "):
			descLines = append(descLines, strings.TrimSpace(strings.TrimPrefix(text, "@Description ")))
		case strings.HasPrefix(text, "@Tag "):
			info.Tag = strings.TrimSpace(strings.TrimPrefix(text, "@Tag "))
		case text == "@BinaryRequest" || strings.HasPrefix(text, "@BinaryRequest "):
			info.BinaryRequestDeclared = true
			info.BinaryRequestCount++
			info.BinaryRequestContentType = strings.TrimSpace(strings.TrimPrefix(text, "@BinaryRequest"))
		case strings.HasPrefix(text, "@Response"):
			rest := strings.TrimSpace(strings.TrimPrefix(text, "@Response"))
			parts := strings.Fields(rest)
			if len(parts) == 0 {
				continue
			}
			info.Response.StatusExpr = "literal:" + parts[0]
			info.Response.HasPayload = false
		case text == "@Pagination" || strings.HasPrefix(text, "@Pagination "):
			info.Response.HasPagination = true
		}
	}
	if len(descLines) > 0 {
		info.Description = strings.Join(descLines, "\n")
	}
}
