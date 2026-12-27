package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"log"
	"mime"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/zakiverse/zakiverse-api/cmd/codegen"
)

// isPointerType reports whether the AST expression is a `*T` pointer type.
// Pointer-typed fields default to not-required, since Go's zero value is nil —
// but a top-level `required` validate rule overrides that; see fieldIsRequired.
func isPointerType(expr ast.Expr) bool {
	_, ok := expr.(*ast.StarExpr)
	return ok
}

// fieldIsRequired reports whether a request field must be present.
//
// A top-level `required` rule OVERRIDES the pointer heuristic. A *T carrying it
// is rejected when nil, so the spec has to say required even though Go's zero
// value is nil — the pointer is there to tell "absent" apart from an explicit
// zero, not to make the field optional. Without this the spec documents such a
// field as optional while the server 400s on absence.
func fieldIsRequired(fieldType ast.Expr, validateTag string, omitempty bool) bool {
	if validateTagRequiresValue(validateTag) {
		return true
	}
	return !omitempty && !strings.Contains(validateTag, "omitempty") && !isPointerType(fieldType)
}

// clearNullableWhenRequired drops the nullable flag a pointer type earns by
// default when the field must be present: nil is exactly what `required`
// rejects, so an explicit JSON null is a 400 rather than an accepted value.
func clearNullableWhenRequired(schema *Schema, validateTag string) {
	if schema != nil && schema.Nullable && validateTagRequiresValue(validateTag) {
		schema.Nullable = false
	}
}

const outputFile = "docs/openapi.json"

var (
	apiVersionPrefix string
	specTitle        string
	specVersion      string
	serverURL        string
)

func main() {
	flag.StringVar(&specTitle, "title", "API", "OpenAPI spec title")
	flag.StringVar(&specVersion, "version", "1.0.0", "OpenAPI spec version")
	flag.StringVar(&apiVersionPrefix, "prefix", "/v1", "API path prefix prepended to every route")
	flag.StringVar(&serverURL, "server", "http://localhost:8080", "Server URL")
	flag.Parse()

	// Git Bash rewrites a bare "/v1" argument to "C:/Program Files/Git/v1".
	if !strings.HasPrefix(apiVersionPrefix, "/") {
		log.Fatalf("openapi: -prefix must start with /, got %q (in Git Bash set MSYS_NO_PATHCONV=1, or use make gen-openapi)", apiVersionPrefix)
	}

	root := "."
	module := codegen.ReadModuleName()

	registry := newTypeRegistry(module, root)
	for _, dir := range []string{
		filepath.Join(root, "src/handler"),
		filepath.Join(root, "src/service"),
		filepath.Join(root, "util/response"),
		filepath.Join(root, "core/pagination"),
		filepath.Join(root, "core/code"),
		filepath.Join(root, "database/model"),
	} {
		registry.loadDirRecursive(dir)
	}
	registry.attachEnumValues()

	routerDir := filepath.Join(root, "src/router")
	var routes []routeInfo
	for _, f := range discoverRouterFiles(routerDir) {
		routes = append(routes, parseRouterFile(f, module, root)...)
	}
	globalMiddlewares := parseGlobalMiddlewares(filepath.Join(routerDir, "router.go"))
	for i := range routes {
		routes[i].Middlewares = append(append([]string{}, globalMiddlewares...), routes[i].Middlewares...)
	}

	codes := loadCodeRegistry(filepath.Join(root, "core/code"))
	mws := loadMiddlewareRegistry(filepath.Join(root, "src/middleware"))
	svcResolver := loadServiceFieldResolver(filepath.Join(root, "src/service/service.go"))
	svcCache := newServiceCodeCache()
	doc := buildDocument(routes, registry, codes, mws, svcResolver, svcCache)

	// A type the walker cannot follow becomes a bare `{"type":"object"}` in the
	// spec — structurally valid, so nothing downstream complains, and clients get
	// an untyped blob. Fail instead of writing that, the same way an unresolvable
	// @Payload already fails.
	if missing := registry.Unresolved(); len(missing) > 0 {
		log.Fatalf("openapi: %d unresolved type(s) reached the API surface:\n  - %s\n\nEach is emitted as an untyped object. Fix the field's type, or make the package parseable.",
			len(missing), strings.Join(missing, "\n  - "))
	}

	if err := os.MkdirAll(filepath.Dir(filepath.Join(root, outputFile)), 0755); err != nil {
		log.Fatalf("mkdir docs: %v", err)
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		log.Fatalf("marshal: %v", err)
	}
	outPath := filepath.Join(root, outputFile)
	if err := os.WriteFile(outPath, out, 0644); err != nil {
		log.Fatalf("write %s: %v", outPath, err)
	}
	fmt.Printf("openapi: wrote %s (%d routes)\n", outPath, len(routes))
}

func buildDocument(routes []routeInfo, reg *typeRegistry, codes *codeRegistry, mws *middlewareRegistry, svcResolver *serviceFieldResolver, svcCache *serviceCodeCache) *Document {
	doc := &Document{
		OpenAPI: "3.0.3",
		Info: Info{
			Title:       specTitle,
			Version:     specVersion,
			Description: "Auto-generated from handler/router source. Do not edit by hand.",
		},
		Servers: []Server{
			{URL: serverURL},
		},
		Paths: map[string]PathItem{},
		Components: Components{
			Schemas: map[string]*Schema{},
			SecuritySchemes: map[string]SecurityScheme{
				"BearerAuth": {
					Type:         "http",
					Scheme:       "bearer",
					BearerFormat: "Firebase ID token",
				},
			},
		},
	}

	// tag name → description ("" for tags that carry none)
	tagSet := map[string]string{}
	// operationId → the route that claimed it. A collision is fatal: client
	// generators key their emitted types on operationId, so two routes sharing one
	// silently collapse into a single entry carrying the WRONG payload type for at
	// least one of them, and `skipLibCheck` hides the duplicate-identifier error.
	// The usual cause is an admin handler tagged with the bare domain name instead
	// of `Admin / <Domain>`.
	operationIDs := map[string]string{}
	for _, route := range routes {
		op, tag := operationFor(route, reg, codes, mws, svcResolver, svcCache)
		if op == nil {
			continue
		}
		path := apiVersionPrefix + pathToOpenAPI(strings.TrimPrefix(route.Path, "/"))
		path = strings.TrimSuffix(path, "/")
		if op.OperationID != "" {
			claim := route.Method + " " + path
			if prev, taken := operationIDs[op.OperationID]; taken {
				log.Fatalf("openapi: operationId %q claimed by both %s and %s — give the admin route the `// @Tag Admin / <Domain>` prefix, or rename one handler method",
					op.OperationID, prev, claim)
			}
			operationIDs[op.OperationID] = claim
		}
		item := doc.Paths[path]
		switch route.Method {
		case "GET":
			item.Get = op
		case "POST":
			item.Post = op
		case "PUT":
			item.Put = op
		case "DELETE":
			item.Delete = op
		case "PATCH":
			item.Patch = op
		}
		doc.Paths[path] = item
		if _, exists := tagSet[tag]; tag != "" && !exists {
			tagSet[tag] = ""
		}
	}

	for name, sch := range envelopeComponents() {
		doc.Components.Schemas[name] = sch
	}
	reg.drainQueue(doc.Components.Schemas)

	for tag, description := range tagSet {
		doc.Tags = append(doc.Tags, Tag{Name: tag, Description: description})
	}
	sort.Slice(doc.Tags, func(i, j int) bool { return doc.Tags[i].Name < doc.Tags[j].Name })

	return doc
}

// operationFor builds the route's operation and the tag it belongs to.
func operationFor(route routeInfo, reg *typeRegistry, codes *codeRegistry, mws *middlewareRegistry, svcResolver *serviceFieldResolver, svcCache *serviceCodeCache) (*Operation, string) {
	info := reg.extractHandlerInfo(route.HandlerPkg, route.HandlerMethod)
	if info == nil {
		log.Printf("openapi: skipping %s %s — handler %s.%s not found",
			route.Method, route.Path, route.HandlerPkg, route.HandlerMethod)
		return nil, ""
	}

	// Walk the handler's file once to collect @ErrorCode references.
	_, pf := reg.findHandlerMethod(route.HandlerPkg, route.HandlerMethod)
	codeNames := extractErrorCodes(pf, "")
	// Auto-detect codes from service methods this handler calls.
	codeNames = append(codeNames, autoDetectErrorCodes(reg, route.HandlerPkg, route.HandlerMethod, svcResolver, svcCache)...)
	// Every route can hit an internal server error — inject it implicitly so
	// handlers don't need to declare it in their @ErrorCode list.
	codeNames = append(codeNames, "HttpInternalServerError")
	// Every middleware on this route contributes its declared codes too.
	var securitySchemes []string
	for _, mwName := range route.Middlewares {
		mwInfo := mws.byName[mwName]
		if mwInfo == nil {
			continue
		}
		codeNames = append(codeNames, mwInfo.CodeNames...)
		if mwInfo.Security != "" {
			securitySchemes = append(securitySchemes, mwInfo.Security)
		}
	}
	var middlewareParams []Parameter
	for _, mwName := range route.Middlewares {
		mwInfo := mws.byName[mwName]
		if mwInfo == nil {
			continue
		}
		middlewareParams = append(middlewareParams, mwInfo.Parameters...)
	}
	codesByStatus := codes.codesByStatus(codeNames)

	op := &Operation{
		Summary:     info.Summary,
		Description: info.Description,
	}

	tag := info.Tag
	if tag == "" {
		tag = inferTag(route.GroupPrefix)
	}
	tag = normalizeTagName(tag)
	if tag != "" {
		op.Tags = []string{tag}
	}

	op.OperationID = getTagName(tag) + route.HandlerMethod

	hasRequestBody, err := applyRequestContract(op, info, reg)
	if err != nil {
		log.Fatalf("openapi: %s %s (%s.%s): %v", route.Method, route.Path, route.HandlerPkg, route.HandlerMethod, err)
	}
	op.Parameters = append(op.Parameters, middlewareParams...)

	op.Responses = map[string]Response{}
	var metaSchema *Schema
	if info.Response.HasPagination {
		if def := reg.lookupInPkg(reg.module+"/core/pagination", "Response"); def != nil {
			metaSchema = &Schema{Ref: "#/components/schemas/" + reg.registerComponent(def)}
		}
	}
	if info.Response.HasPayload && info.Response.StructDef != nil {
		payload := &Schema{Ref: "#/components/schemas/" + reg.registerComponent(info.Response.StructDef)}
		if info.Response.IsList {
			payload = &Schema{Type: "array", Items: payload}
		}
		statusCode := mapStatusExpr(info.Response.StatusExpr)
		op.Responses[statusCode] = Response{
			Description: "Success",
			Content:     successEnvelopeContent(payload, metaSchema),
		}
	} else {
		statusCode := mapStatusExpr(info.Response.StatusExpr)
		if statusCode == "" {
			statusCode = "200"
		}
		response := Response{
			Description: "Success",
		}
		if statusCode != "204" {
			response.Content = successEnvelopeContent(nil, metaSchema)
		}
		op.Responses[statusCode] = response
	}

	// 400 is implicit when the handler validates a request body.
	if hasRequestBody {
		if _, exists := op.Responses["400"]; !exists {
			op.Responses["400"] = Response{
				Description: statusDescription("400"),
				Content:     errorEnvelopeContent(),
			}
		}
	}

	// For every status that has codes (from handler @ErrorCode + middleware
	// @ErrorCode + always-injected HttpInternalServerError), emit an inline
	// response with the codes constrained as an enum on error.code.
	for status, codeValues := range codesByStatus {
		op.Responses[status] = Response{
			Description: statusDescription(status),
			Content:     errorEnvelopeContentWithCodes(codeValues),
		}
	}

	op.Security = []map[string][]string{}
	for _, scheme := range securitySchemes {
		op.Security = append(op.Security, map[string][]string{scheme: {}})
	}

	// Route-based permission keys: prepend the API version prefix so the value
	// matches the resolver's key shape (e.g. "GET:/v1/admin/chart/:id").
	if strings.Contains(route.Permission, ":/") {
		op.Permission = route.Permission
	} else if strings.Contains(route.Permission, ":") {
		// Format is "METHOD:adminPath" — re-emit with /v1 prefix
		parts := strings.SplitN(route.Permission, ":", 2)
		op.Permission = parts[0] + ":" + apiVersionPrefix + "/" + strings.TrimPrefix(parts[1], "/")
	} else {
		op.Permission = route.Permission
	}

	return op, tag
}

// applyRequestContract emits handler-local request bindings and the optional
// function-level binary request body. Binary bodies are intentionally exclusive
// with JSON and multipart bodies so one annotation cannot silently overwrite
// another in the generated contract.
func applyRequestContract(op *Operation, info *handlerInfo, reg *typeRegistry) (bool, error) {
	hasStructuredBody := false
	for _, b := range info.Bindings {
		if b.StructDef == nil {
			continue
		}
		switch b.Kind {
		case "json":
			schema := reg.structSchema(b.StructDef)
			op.RequestBody = &RequestBody{
				Required: true,
				Content: map[string]MediaType{
					"application/json": {Schema: schema},
				},
			}
			hasStructuredBody = true
		case "form":
			schema := formSchemaFromStruct(b.StructDef, reg)
			op.RequestBody = &RequestBody{
				Required: true,
				Content: map[string]MediaType{
					"multipart/form-data": {Schema: schema},
				},
			}
			hasStructuredBody = true
		case "uri":
			op.Parameters = append(op.Parameters, paramsFromStruct(b.StructDef, reg, "path")...)
		case "query":
			op.Parameters = append(op.Parameters, paramsFromStruct(b.StructDef, reg, "query")...)
		case "header":
			op.Parameters = append(op.Parameters, paramsFromStruct(b.StructDef, reg, "header")...)
		}
	}

	if !info.BinaryRequestDeclared {
		return hasStructuredBody, nil
	}
	if info.BinaryRequestCount != 1 {
		return false, fmt.Errorf("@BinaryRequest must be declared exactly once")
	}
	if hasStructuredBody {
		return false, fmt.Errorf("@BinaryRequest cannot coexist with a JSON or multipart request body")
	}
	contentType, params, err := mime.ParseMediaType(info.BinaryRequestContentType)
	if err != nil || contentType == "" || len(params) != 0 {
		return false, fmt.Errorf("@BinaryRequest requires one media type without parameters, got %q", info.BinaryRequestContentType)
	}

	op.RequestBody = &RequestBody{
		Required: true,
		Content: map[string]MediaType{
			contentType: {Schema: &Schema{Type: "string", Format: "binary"}},
		},
	}
	return true, nil
}

func paramsFromStruct(def *structDef, reg *typeRegistry, in string) []Parameter {
	var params []Parameter
	tagKey := "uri"
	switch in {
	case "query":
		tagKey = "form"
	case "header":
		tagKey = "header"
	}
	for _, field := range def.node.Fields.List {
		if len(field.Names) == 0 {
			embedded := reg.resolveStructDef(field.Type, def.imports, def.pkgPath)
			if embedded != nil {
				params = append(params, paramsFromStruct(embedded, reg, in)...)
			}
			continue
		}
		name, omitempty := tagFieldName(field, tagKey)
		if name == "" || name == "-" {
			continue
		}
		schema := reg.fieldSchema(field.Type, def.imports, def.pkgPath)
		if doc := fieldDoc(field); doc != "" {
			if schema.Description != "" {
				schema.Description = doc + "\n\n" + schema.Description
			} else {
				schema.Description = doc
			}
		}
		validateTag := structTag(field, "validate")
		if validateTag != "" {
			if schema.Description != "" {
				schema.Description += "\n\n"
			}
			schema.Description += "Validation: " + validateTag
		}
		applyValidateEnum(schema, validateTag)
		clearNullableWhenRequired(schema, validateTag)
		required := fieldIsRequired(field.Type, validateTag, omitempty)
		if in == "path" {
			required = true
		}
		params = append(params, Parameter{
			Name:     name,
			In:       in,
			Required: required,
			Schema:   schema,
		})
	}
	return params
}

func formSchemaFromStruct(def *structDef, reg *typeRegistry) *Schema {
	schema := &Schema{
		Type:       "object",
		Properties: map[string]*Schema{},
	}
	var required []string

	for _, field := range def.node.Fields.List {
		if len(field.Names) == 0 {
			embedded := reg.resolveStructDef(field.Type, def.imports, def.pkgPath)
			if embedded == nil {
				continue
			}
			sub := formSchemaFromStruct(embedded, reg)
			for k, v := range sub.Properties {
				if _, exists := schema.Properties[k]; !exists {
					schema.Properties[k] = v
				}
			}
			required = append(required, sub.Required...)
			continue
		}

		name, omitempty := tagFieldName(field, "form")
		if name == "" || name == "-" {
			continue
		}
		fs := reg.fieldSchema(field.Type, def.imports, def.pkgPath)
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
		schema.Properties[name] = fs
		if !omitempty && !strings.Contains(validateTag, "omitempty") && !isPointerType(field.Type) {
			required = append(required, name)
		}
	}

	if len(required) > 0 {
		schema.Required = required
	}
	return schema
}

var httpStatusExprToCode = map[string]string{
	"http.StatusOK":                   "200",
	"http.StatusCreated":              "201",
	"http.StatusAccepted":             "202",
	"http.StatusNonAuthoritativeInfo": "203",
	"http.StatusNoContent":            "204",
	"http.StatusResetContent":         "205",
	"http.StatusPartialContent":       "206",
	"http.StatusMovedPermanently":     "301",
	"http.StatusFound":                "302",
	"http.StatusSeeOther":             "303",
	"http.StatusNotModified":          "304",
	"http.StatusTemporaryRedirect":    "307",
	"http.StatusPermanentRedirect":    "308",
}

func mapStatusExpr(expr string) string {
	if after, ok := strings.CutPrefix(expr, "literal:"); ok {
		return after
	}
	if code, ok := httpStatusExprToCode[expr]; ok {
		return code
	}
	return "200"
}

// inferTag picks a single tag from the route path: the first non-parameter
// segment, title-cased. Override per-handler with `// @Tag <name>` when you
// want a different grouping (e.g. "Admin Song" instead of "Admin").
// inferTag derives a tag from the router's GROUP hierarchy (the path
// contributed by Group() calls, excluding the inline route path). Each
// nested Group level becomes a slash-separated segment, which most OpenAPI
// UIs render as visual hierarchy. Override per-handler with `// @Tag <name>`.
//
// Examples (groupPrefix → tag):
//
//	"auth"        → "Auth"
//	"account"     → "Account"
//	"admin/song"  → "Admin / Song"
//	"admin/chart" → "Admin / Chart"
func inferTag(groupPrefix string) string {
	var parts []string
	for p := range strings.SplitSeq(strings.TrimPrefix(groupPrefix, "/"), "/") {
		if p == "" || strings.HasPrefix(p, ":") {
			continue
		}
		parts = append(parts, title(p))
	}
	return strings.Join(parts, " / ")
}

func getTagName(inferTag string) string {
	result := strings.ReplaceAll(inferTag, " ", "")
	result = strings.ReplaceAll(result, "/", "")
	return result
}
