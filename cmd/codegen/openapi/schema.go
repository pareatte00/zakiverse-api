package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type structDef struct {
	pkgPath    string
	name       string
	node       *ast.StructType
	sliceElt   ast.Expr // non-nil if this is a named slice type (`type T []X`)
	scalar     string   // non-empty if this is a named scalar (`type T string`); holds the primitive name
	enumValues []string // populated when the scalar has matching const declarations
	imports    map[string]string
	doc        *ast.CommentGroup
}

// IsSlice returns true if this def is a named slice type rather than a struct.
func (d *structDef) IsSlice() bool { return d.sliceElt != nil }

// IsScalar returns true if this def is a named primitive (`type Kind string`).
func (d *structDef) IsScalar() bool { return d.scalar != "" }

type parsedFile struct {
	pkgPath string
	path    string
	file    *ast.File
	imports map[string]string
	fset    *token.FileSet
}

type typeRegistry struct {
	module  string
	root    string
	structs map[string]*structDef
	files   map[string][]*parsedFile
	queue   map[string]bool
	used    map[string]bool
	// loaded tracks packages already parsed, so the lazy loader neither reparses
	// nor double-counts enum values.
	loaded map[string]bool
	// unresolved collects every type the walker could not follow. Reported as a
	// hard failure after the document is built, because the fallback schema
	// (`{"type":"object"}`) is a valid-looking lie that clients cannot use.
	unresolved map[string]bool
	// componentOwner maps an emitted component name to the pkg-qualified type
	// that claimed it, so a second type landing on the same name is caught
	// instead of silently dropped.
	componentOwner map[string]string
}

func newTypeRegistry(module, root string) *typeRegistry {
	return &typeRegistry{
		module:  module,
		root:    root,
		structs: map[string]*structDef{},
		files:   map[string][]*parsedFile{},
		queue:   map[string]bool{},
		used:    map[string]bool{},
		loaded:  map[string]bool{},

		unresolved:     map[string]bool{},
		componentOwner: map[string]string{},
	}
}

// markUnresolved records a type the walker could not follow and returns the
// placeholder schema, so generation completes and every miss is reported at once
// rather than one per run.
func (r *typeRegistry) markUnresolved(name string) *Schema {
	r.unresolved[name] = true
	return &Schema{Type: "object", Description: "unresolved: " + name}
}

// Unresolved returns the recorded misses, sorted.
func (r *typeRegistry) Unresolved() []string {
	out := make([]string, 0, len(r.unresolved))
	for name := range r.unresolved {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

func (r *typeRegistry) loadDirRecursive(dir string) {
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		r.loadFile(path)
		return nil
	})
}

func (r *typeRegistry) loadFile(path string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		log.Fatalf("parse %s: %v", path, err)
	}

	pkgPath := dirToImportPath(r.module, r.root, filepath.Dir(path))
	r.loaded[pkgPath] = true
	imports := parseImports(f)
	r.files[pkgPath] = append(r.files[pkgPath], &parsedFile{
		pkgPath: pkgPath,
		path:    path,
		file:    f,
		imports: imports,
		fset:    fset,
	})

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
			key := pkgPath + "." + ts.Name.Name
			if _, exists := r.structs[key]; exists {
				continue
			}
			// Doc comment may live on the spec (multi-spec block) or the GenDecl (single-spec block).
			doc := ts.Doc
			if doc == nil && len(gen.Specs) == 1 {
				doc = gen.Doc
			}
			switch t := ts.Type.(type) {
			case *ast.StructType:
				r.structs[key] = &structDef{
					pkgPath: pkgPath,
					name:    ts.Name.Name,
					node:    t,
					imports: imports,
					doc:     doc,
				}
			case *ast.ArrayType:
				r.structs[key] = &structDef{
					pkgPath:  pkgPath,
					name:     ts.Name.Name,
					sliceElt: t.Elt,
					imports:  imports,
					doc:      doc,
				}
			case *ast.Ident:
				// Named scalar (`type Kind string`): register as scalar so
				// downstream emits {type, enum} instead of "unresolved".
				if primitiveSchema(t.Name) != nil {
					r.structs[key] = &structDef{
						pkgPath: pkgPath,
						name:    ts.Name.Name,
						scalar:  t.Name,
						imports: imports,
						doc:     doc,
					}
				}
			}
		}
	}
}

func parseImports(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		var name string
		if imp.Name != nil {
			name = imp.Name.Name
		} else {
			name = filepath.Base(path)
		}
		out[name] = path
	}
	return out
}

func dirToImportPath(module, root, dir string) string {
	absRoot, _ := filepath.Abs(root)
	absDir, _ := filepath.Abs(dir)
	rel, err := filepath.Rel(absRoot, absDir)
	if err != nil || rel == "." {
		return module
	}
	return module + "/" + filepath.ToSlash(rel)
}

func (r *typeRegistry) lookupInPkg(pkgPath, name string) *structDef {
	if def := r.structs[pkgPath+"."+name]; def != nil {
		return def
	}
	// Not seen yet: parse the package on demand. Without this, a type reaching the
	// API surface from a package outside the eagerly-scanned roots is emitted as
	// `{"type":"object","description":"unresolved: ..."}` while codegen still
	// exits 0 — a silently wrong contract that only a grep would catch.
	if !r.ensurePkgLoaded(pkgPath) {
		return nil
	}
	return r.structs[pkgPath+"."+name]
}

// ensurePkgLoaded parses every non-test file of an in-module package and attaches
// its enum values. Reports whether anything new was loaded.
func (r *typeRegistry) ensurePkgLoaded(pkgPath string) bool {
	if r.loaded[pkgPath] || !strings.HasPrefix(pkgPath, r.module) {
		return false
	}
	r.loaded[pkgPath] = true

	rel := strings.TrimPrefix(strings.TrimPrefix(pkgPath, r.module), "/")
	entries, err := os.ReadDir(filepath.Join(r.root, filepath.FromSlash(rel)))
	if err != nil {
		return false
	}

	loadedAny := false
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		r.loadFile(filepath.Join(r.root, filepath.FromSlash(rel), name))
		loadedAny = true
	}
	if loadedAny {
		r.attachEnumValuesForPkg(pkgPath)
	}
	return loadedAny
}

// attachEnumValues walks every parsed file for `const ( X T = "..." ... )`
// blocks and appends string-literal values to any scalar def whose type
// matches. Subsequent specs in a typed block inherit the type from the first
// (Go's const block continuation rule), which is preserved via currentType.
func (r *typeRegistry) attachEnumValues() {
	for pkgPath := range r.files {
		r.attachEnumValuesForPkg(pkgPath)
	}
}

// attachEnumValuesForPkg does the same for one package, so a lazily loaded
// package still gets its enum values. Appends are guarded against duplicates,
// which keeps it safe to call more than once for the same package.
func (r *typeRegistry) attachEnumValuesForPkg(pkgPath string) {
	for _, pf := range r.files[pkgPath] {
		for _, decl := range pf.file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			var currentType *ast.Ident
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				if vs.Type != nil {
					if id, ok := vs.Type.(*ast.Ident); ok {
						currentType = id
					} else {
						currentType = nil
					}
				}
				if currentType == nil {
					continue
				}
				def := r.structs[pf.pkgPath+"."+currentType.Name]
				if def == nil || !def.IsScalar() {
					continue
				}
				for _, val := range vs.Values {
					lit, ok := val.(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					v := strings.Trim(lit.Value, `"`)
					if !slices.Contains(def.enumValues, v) {
						def.enumValues = append(def.enumValues, v)
					}
				}
			}
		}
	}
}

func (r *typeRegistry) componentName(pkgPath, name string) string {
	parts := strings.Split(pkgPath, "/")
	last := ""
	if len(parts) > 0 {
		last = parts[len(parts)-1]
	}
	// Shared model packages: keep the type name as-is.
	if last == "model" {
		return name
	}
	// Otherwise prefix with the package's directory name to disambiguate
	// local types like `createOneResponse` across handler packages.
	suffix := title(last)
	// handler/admin/<domain> and handler/client/<domain> are two DIFFERENT
	// surfaces sharing one directory name, so the domain alone is not unique:
	// both mission packages name their response `findOneByIdResponse` and would
	// land on `MissionFindOneByIdResponse`, where whichever drained first
	// silently won and typed the other with its shape. The admin side carries the
	// prefix, matching the `Admin / <Domain>` tag convention operationIds use.
	if len(parts) >= 2 && parts[len(parts)-2] == "admin" {
		suffix = "Admin" + suffix
	}
	if suffix == "" || strings.HasPrefix(name, suffix) {
		return name
	}
	return suffix + title(name)
}

func (r *typeRegistry) registerComponent(def *structDef) string {
	cn := r.componentName(def.pkgPath, def.name)
	r.used[cn] = true
	r.queue[def.pkgPath+"."+def.name] = true
	return cn
}

func (r *typeRegistry) drainQueue(out map[string]*Schema) {
	for {
		var key string
		for k := range r.queue {
			key = k
			delete(r.queue, k)
			break
		}
		if key == "" {
			return
		}
		def := r.structs[key]
		if def == nil {
			continue
		}
		cn := r.componentName(def.pkgPath, def.name)
		if prev, exists := r.componentOwner[cn]; exists {
			// Same type reached twice — nothing to do.
			if prev == key {
				continue
			}
			// Two DIFFERENT types claiming one component name. Previously the
			// first drained won and the loser was published under a schema
			// describing something else entirely, with a green build.
			log.Fatalf("openapi: component %q claimed by both %s and %s — rename one of the structs so each schema describes exactly one type",
				cn, prev, key)
		}
		r.componentOwner[cn] = key
		out[cn] = r.structSchema(def)
	}
}

func (r *typeRegistry) structSchema(def *structDef) *Schema {
	// Named scalar (e.g. `type Kind string`): emit primitive schema with enum
	// values when matching const declarations were found.
	if def.IsScalar() {
		s := primitiveSchema(def.scalar)
		if s == nil {
			s = &Schema{Type: "object"}
		}
		if len(def.enumValues) > 0 {
			s.Enum = stringEnum(def.enumValues)
		}
		if def.doc != nil {
			s.Description = strings.TrimSpace(def.doc.Text())
		}
		return s
	}

	// Named slice type: emit an array schema referencing the element type.
	if def.IsSlice() {
		return &Schema{
			Type:  "array",
			Items: r.fieldSchema(def.sliceElt, def.imports, def.pkgPath),
		}
	}

	schema := &Schema{
		Type:       "object",
		Properties: map[string]*Schema{},
	}
	var required []string

	for _, field := range def.node.Fields.List {
		if len(field.Names) == 0 {
			r.mergeEmbedded(field.Type, def.imports, def.pkgPath, schema, &required)
			continue
		}
		jsonName, omitempty := jsonFieldName(field)
		if jsonName == "-" {
			continue
		}
		for _, fn := range field.Names {
			name := jsonName
			if name == "" {
				name = fn.Name
			}
			fs := r.fieldSchema(field.Type, def.imports, def.pkgPath)
			if format := structTag(field, "format"); format != "" {
				fs.Format = format
			}
			if doc := fieldDoc(field); doc != "" {
				if fs.Description != "" {
					fs.Description = doc + "\n\n" + fs.Description
				} else {
					fs.Description = doc
				}
			}
			validateTag := structTag(field, "validate")
			if validateTag != "" {
				if fs.Description != "" {
					fs.Description += "\n\n"
				}
				fs.Description += "Validation: " + validateTag
			}
			applyValidateEnum(fs, validateTag)
			clearNullableWhenRequired(fs, validateTag)
			schema.Properties[name] = fs
			if fieldIsRequired(field.Type, validateTag, omitempty) {
				required = append(required, name)
			}
		}
	}

	if len(required) > 0 {
		schema.Required = required
	}
	return schema
}

// mergeEmbedded inlines the fields of an embedded struct into the parent
// schema (matches Go's JSON marshalling behavior for embedded fields).
func (r *typeRegistry) mergeEmbedded(expr ast.Expr, imports map[string]string, currentPkg string, into *Schema, required *[]string) {
	embedded := r.resolveStructDef(expr, imports, currentPkg)
	if embedded == nil || embedded.IsSlice() {
		return
	}
	sub := r.structSchema(embedded)
	for k, v := range sub.Properties {
		if _, exists := into.Properties[k]; !exists {
			into.Properties[k] = v
		}
	}
	*required = append(*required, sub.Required...)
}

func (r *typeRegistry) resolveStructDef(expr ast.Expr, imports map[string]string, currentPkg string) *structDef {
	switch t := expr.(type) {
	case *ast.Ident:
		return r.lookupInPkg(currentPkg, t.Name)
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		if !ok {
			return nil
		}
		path := imports[pkg.Name]
		if path == "" {
			return nil
		}
		return r.lookupInPkg(path, t.Sel.Name)
	case *ast.StarExpr:
		return r.resolveStructDef(t.X, imports, currentPkg)
	}
	return nil
}

func (r *typeRegistry) fieldSchema(expr ast.Expr, imports map[string]string, currentPkg string) *Schema {
	switch t := expr.(type) {
	case *ast.Ident:
		if s := primitiveSchema(t.Name); s != nil {
			return s
		}
		if t.Name == "any" {
			return &Schema{} // same as an inline interface{}: any JSON value
		}
		if def := r.lookupInPkg(currentPkg, t.Name); def != nil {
			cn := r.registerComponent(def)
			return &Schema{Ref: "#/components/schemas/" + cn}
		}
		return r.markUnresolved(t.Name)

	case *ast.StarExpr:
		if isMultipartFileHeader(t.X) {
			return multipartFileHeaderSchema()
		}
		s := r.fieldSchema(t.X, imports, currentPkg)
		if s.Ref != "" {
			return &Schema{Nullable: true, AllOf: []*Schema{s}}
		}
		s.Nullable = true
		return s

	case *ast.ArrayType:
		inner := r.fieldSchema(t.Elt, imports, currentPkg)
		return &Schema{Type: "array", Items: inner}

	case *ast.SelectorExpr:
		pkgIdent, ok := t.X.(*ast.Ident)
		if !ok {
			return &Schema{Type: "object"}
		}
		pkgName := pkgIdent.Name
		typeName := t.Sel.Name
		if pkgName == "multipart" && typeName == "FileHeader" {
			return multipartFileHeaderSchema()
		}
		if s := wellKnownSchema(pkgName, typeName); s != nil {
			return s
		}
		importPath := imports[pkgName]
		if importPath == "" {
			return r.markUnresolved(pkgName + "." + typeName)
		}
		if def := r.lookupInPkg(importPath, typeName); def != nil {
			cn := r.registerComponent(def)
			return &Schema{Ref: "#/components/schemas/" + cn}
		}
		return r.markUnresolved(importPath + "." + typeName)

	case *ast.MapType:
		return &Schema{Type: "object", AdditionalProperties: true}

	case *ast.InterfaceType:
		return &Schema{}

	default:
		return &Schema{Type: "object"}
	}
}

func primitiveSchema(name string) *Schema {
	switch name {
	case "string":
		return &Schema{Type: "string"}
	case "bool":
		return &Schema{Type: "boolean"}
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64":
		return &Schema{Type: "integer"}
	case "float32", "float64":
		return &Schema{Type: "number"}
	case "byte", "rune":
		return &Schema{Type: "integer"}
	}
	return nil
}

func wellKnownSchema(pkg, name string) *Schema {
	switch pkg + "." + name {
	case "time.Time":
		return &Schema{Type: "string", Format: "date-time"}
	case "uuid.UUID":
		return &Schema{Type: "string", Format: "uuid"}
	case "json.RawMessage":
		return &Schema{Type: "object"}
	case "decimal.Decimal":
		return &Schema{Type: "string", Format: "decimal"}
	}
	return nil
}

func isMultipartFileHeader(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkgIdent, ok := sel.X.(*ast.Ident)
	return ok && pkgIdent.Name == "multipart" && sel.Sel.Name == "FileHeader"
}

func multipartFileHeaderSchema() *Schema {
	return &Schema{Type: "string", Format: "binary"}
}

// fieldDoc returns the field's leading doc comment, falling back to the
// trailing line comment, with whitespace trimmed. Empty string if neither.
// Used as the human-readable description on the OpenAPI schema/parameter.
func fieldDoc(field *ast.Field) string {
	if field.Doc != nil {
		return strings.TrimSpace(field.Doc.Text())
	}
	if field.Comment != nil {
		return strings.TrimSpace(field.Comment.Text())
	}
	return ""
}

func jsonFieldName(field *ast.Field) (name string, omitempty bool) {
	return splitTag(structTag(field, "json"))
}

func structTag(field *ast.Field, key string) string {
	if field.Tag == nil {
		return ""
	}
	raw := strings.Trim(field.Tag.Value, "`")
	return reflect.StructTag(raw).Get(key)
}

func tagFieldName(field *ast.Field, key string) (name string, omitempty bool) {
	return splitTag(structTag(field, key))
}

func splitTag(tag string) (name string, omitempty bool) {
	if tag == "" {
		return "", false
	}
	parts := strings.Split(tag, ",")
	for _, p := range parts[1:] {
		if p == "omitempty" {
			omitempty = true
		}
	}
	return parts[0], omitempty
}

func title(s string) string {
	if s == "" {
		return s
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-'
	})
	if len(parts) == 0 {
		return ""
	}
	for i, part := range parts {
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "")
}

func normalizeTagName(tag string) string {
	if tag == "" {
		return ""
	}
	parts := strings.Split(tag, "/")
	for i, part := range parts {
		parts[i] = title(strings.TrimSpace(part))
	}
	return strings.Join(parts, " / ")
}

// applyValidateEnum lifts a validator `oneof=` rule into the schema's enum, so a
// closed set of values is machine-readable instead of buried in prose.
//
// Without it the only record of "draft | scheduled | published | unpublished" is
// a Go struct tag and a doc comment, and every generated client types the field
// as a bare string — which is how a typo reaches a request nobody rejects until
// run time.
//
// `dive` means the rule applies to the ELEMENTS of a slice, so the enum lands on
// items rather than on the array itself.
func applyValidateEnum(schema *Schema, validateTag string) {
	raw := oneofValues(validateTag)
	if len(raw) == 0 || schema == nil {
		return
	}
	// `dive` means the rule applies to the elements, so a slice carries its enum
	// on items.
	target := schema
	if schema.Type == "array" && schema.Items != nil {
		target = schema.Items
	}

	values, ok := typedEnum(target.Type, raw)
	if !ok {
		// A numeric field whose oneof does not parse as numbers. Emitting the
		// strings anyway would contradict `type: integer` and make the whole spec
		// invalid, so the constraint stays in the description only.
		return
	}
	target.Enum = values
}

// typedEnum coerces the raw oneof values to match the schema's own type.
//
// The spec is invalid if they disagree — "type": "integer" with "2" as a string
// is rejected by every validator — and that is worth catching here rather than
// shipping a spec that only fails in someone else's toolchain.
func typedEnum(schemaType string, raw []string) ([]any, bool) {
	out := make([]any, 0, len(raw))
	for _, v := range raw {
		switch schemaType {
		case "integer":
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return nil, false
			}
			out = append(out, n)
		case "number":
			f, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return nil, false
			}
			out = append(out, f)
		case "boolean":
			b, err := strconv.ParseBool(v)
			if err != nil {
				return nil, false
			}
			out = append(out, b)
		default:
			out = append(out, v)
		}
	}
	return out, true
}

// stringEnum lifts a plain string list into the schema's []any enum.
func stringEnum(values []string) []any {
	if len(values) == 0 {
		return nil
	}
	out := make([]any, len(values))
	for i, v := range values {
		out[i] = v
	}
	return out
}

// oneofValues extracts the allowed values from a validator tag, or nil when it
// declares no closed set.
//
// Only `oneof` is read. Rules like `min`/`max` are range constraints the schema
// has its own fields for, and translating them here would put the same
// constraint in two places that could disagree.
func oneofValues(validateTag string) []string {
	for _, rule := range strings.Split(validateTag, ",") {
		rule = strings.TrimSpace(rule)
		if !strings.HasPrefix(rule, "oneof=") {
			continue
		}
		// go-playground splits on spaces, and quotes a value that contains one.
		// Nothing in this API does, so an unquoted split is enough — and a value
		// that needed quoting would show up here as two entries rather than
		// silently wrong.
		return strings.Fields(strings.TrimPrefix(rule, "oneof="))
	}
	return nil
}
