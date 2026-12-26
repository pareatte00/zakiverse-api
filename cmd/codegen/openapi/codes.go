package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"path/filepath"
	"regexp"
	"strings"
)

// codeEntry represents one error code constant from core/code/*.go.
type codeEntry struct {
	Name    string // e.g. "HttpInternalServerError"
	Value   string // e.g. "HTP-500"
	Status  string // e.g. "500"
	Message string // EN locale message, e.g. "Internal server error"
}

// codeRegistry maps code variable name → codeEntry.
type codeRegistry struct {
	byName map[string]*codeEntry
}

var codeRegistryExcludeFiles = map[string]bool{
	"error.go":     true,
	"generated.go": true,
}

func loadCodeRegistry(dir string) *codeRegistry {
	reg := &codeRegistry{byName: map[string]*codeEntry{}}
	matches, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	reHttp := regexp.MustCompile(`^//\s*@Http\s+(\S+)`)
	reLocaleEN := regexp.MustCompile(`^//\s*@Locale\s+EN\s+"([^"]*)"`)

	for _, path := range matches {
		if codeRegistryExcludeFiles[filepath.Base(path)] {
			continue
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			log.Fatalf("parse %s: %v", path, err)
		}
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				vspec, ok := spec.(*ast.ValueSpec)
				if !ok || vspec.Doc == nil || len(vspec.Names) != 1 || len(vspec.Values) != 1 {
					continue
				}
				lit, ok := vspec.Values[0].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				value := strings.Trim(lit.Value, `"`)
				var status, message string
				for _, c := range vspec.Doc.List {
					text := strings.TrimSpace(c.Text)
					if m := reHttp.FindStringSubmatch(text); m != nil {
						status = m[1]
					}
					if m := reLocaleEN.FindStringSubmatch(text); m != nil {
						message = m[1]
					}
				}
				if status == "" {
					continue
				}
				reg.byName[vspec.Names[0].Name] = &codeEntry{
					Name:    vspec.Names[0].Name,
					Value:   value,
					Status:  status,
					Message: message,
				}
			}
		}
	}
	return reg
}

// extractErrorCodes finds the `@ErrorCode` annotated `var _ = []code.Code{...}`
// declaration in the handler's file and returns the referenced code names.
func extractErrorCodes(pf *parsedFile, methodFile string) []string {
	if pf == nil {
		return nil
	}
	var out []string
	for _, decl := range pf.file.Decls {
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
				sel, ok := elt.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				out = append(out, sel.Sel.Name)
			}
		}
	}
	_ = methodFile
	return out
}

func hasAnnotation(doc *ast.CommentGroup, tag string) bool {
	for _, c := range doc.List {
		text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
		if text == tag || strings.HasPrefix(text, tag+" ") {
			return true
		}
	}
	return false
}

// codesByStatus groups a list of code names by their HTTP status.
// Unknown names are skipped silently (they should fail Go compile anyway).
// Duplicate values within the same status are de-duplicated.
func (r *codeRegistry) codesByStatus(names []string) map[string][]string {
	out := map[string][]string{}
	seen := map[string]bool{}
	for _, name := range names {
		entry := r.byName[name]
		if entry == nil {
			continue
		}
		key := entry.Status + "/" + entry.Value
		if seen[key] {
			continue
		}
		seen[key] = true
		out[entry.Status] = append(out[entry.Status], entry.Value)
	}
	return out
}
