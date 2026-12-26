package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseHandlerDocBinaryRequest(t *testing.T) {
	reg := newTypeRegistry("example.test/api", t.TempDir())
	info := &handlerInfo{}
	reg.parseHandlerDoc(&ast.CommentGroup{List: []*ast.Comment{
		{Text: "// @BinaryRequest application/zstd"},
	}}, info)

	if !info.BinaryRequestDeclared {
		t.Fatal("BinaryRequestDeclared = false")
	}
	if got, want := info.BinaryRequestContentType, "application/zstd"; got != want {
		t.Errorf("BinaryRequestContentType = %q, want %q", got, want)
	}
	if got, want := info.BinaryRequestCount, 1; got != want {
		t.Errorf("BinaryRequestCount = %d, want %d", got, want)
	}
}

func TestApplyRequestContractEmitsBinaryBodyAndRequiredHeaders(t *testing.T) {
	reg := newTypeRegistry("example.test/api", t.TempDir())
	headerDef := parseTestStruct(t, "package test\n\n"+
		"// @Header\n"+
		"type requestHeaders struct {\n"+
		"\tFormat string `header:\"X-Play-Log-Format\" validate:\"required,oneof=gplb-v1\"`\n"+
		"\tLength int64 `header:\"X-Uncompressed-Length\" validate:\"required,gt=0\"`\n"+
		"\tDigest string `header:\"X-Uncompressed-SHA256\" validate:\"required,len=64,lowercase,hexadecimal\"`\n"+
		"}\n", "requestHeaders")
	info := &handlerInfo{
		BinaryRequestDeclared:    true,
		BinaryRequestContentType: "application/zstd",
		BinaryRequestCount:       1,
		Bindings: []bindingInfo{{
			Kind:      "header",
			StructDef: headerDef,
		}},
	}
	op := &Operation{}

	hasBody, err := applyRequestContract(op, info, reg)
	if err != nil {
		t.Fatalf("applyRequestContract() error = %v", err)
	}
	if !hasBody {
		t.Fatal("hasBody = false")
	}
	if op.RequestBody == nil || !op.RequestBody.Required {
		t.Fatalf("RequestBody = %#v, want required body", op.RequestBody)
	}
	media, ok := op.RequestBody.Content["application/zstd"]
	if !ok {
		t.Fatalf("request content = %#v, want application/zstd", op.RequestBody.Content)
	}
	if media.Schema == nil || media.Schema.Type != "string" || media.Schema.Format != "binary" {
		t.Fatalf("binary schema = %#v, want string/binary", media.Schema)
	}
	if got, want := len(op.Parameters), 3; got != want {
		t.Fatalf("header parameter count = %d, want %d: %#v", got, want, op.Parameters)
	}
	for _, param := range op.Parameters {
		if param.In != "header" {
			t.Errorf("parameter %q in = %q, want header", param.Name, param.In)
		}
		if !param.Required {
			t.Errorf("parameter %q is not required", param.Name)
		}
	}
}

func TestApplyRequestContractRejectsBinaryWithStructuredBody(t *testing.T) {
	reg := newTypeRegistry("example.test/api", t.TempDir())
	bodyDef := parseTestStruct(t, "package test\n"+
		"type requestBody struct {\n"+
		"\tValue string `json:\"value\" validate:\"required\"`\n"+
		"}\n", "requestBody")

	for _, kind := range []string{"json", "form"} {
		t.Run(kind, func(t *testing.T) {
			info := &handlerInfo{
				BinaryRequestDeclared:    true,
				BinaryRequestContentType: "application/zstd",
				BinaryRequestCount:       1,
				Bindings: []bindingInfo{{
					Kind:      kind,
					StructDef: bodyDef,
				}},
			}
			_, err := applyRequestContract(&Operation{}, info, reg)
			if err == nil || !strings.Contains(err.Error(), "cannot coexist") {
				t.Fatalf("error = %v, want binary/structured conflict", err)
			}
		})
	}
}

func TestAnnotationBinderKindHeader(t *testing.T) {
	if got, want := annotationBinderKind("@Header"), "header"; got != want {
		t.Errorf("annotationBinderKind(@Header) = %q, want %q", got, want)
	}
}

func TestExtractHandlerInfoFindsLocalHeadersAndBinaryRequest(t *testing.T) {
	root := t.TempDir()
	source := "package handler\n\n" +
		"type Handler struct{}\n\n" +
		"// @Header\n" +
		"type uploadHeaders struct {\n" +
		"\tFormat string `header:\"X-Play-Log-Format\" validate:\"required\"`\n" +
		"}\n\n" +
		"// @BinaryRequest application/zstd\n" +
		"func (h Handler) Upload() {}\n"
	path := filepath.Join(root, "upload.go")
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatalf("write test handler: %v", err)
	}

	reg := newTypeRegistry("example.test/api", root)
	reg.loadFile(path)
	info := reg.extractHandlerInfo("example.test/api", "Upload")
	if info == nil {
		t.Fatal("handler info was not extracted")
	}
	if !info.BinaryRequestDeclared || info.BinaryRequestContentType != "application/zstd" {
		t.Fatalf("binary request = declared:%v content-type:%q", info.BinaryRequestDeclared, info.BinaryRequestContentType)
	}
	if got, want := len(info.Bindings), 1; got != want {
		t.Fatalf("binding count = %d, want %d: %#v", got, want, info.Bindings)
	}
	if info.Bindings[0].Kind != "header" || info.Bindings[0].StructName != "uploadHeaders" {
		t.Fatalf("binding = %#v, want handler-local header", info.Bindings[0])
	}
}

func parseTestStruct(t *testing.T, source, name string) *structDef {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "test.go", source, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse test source: %v", err)
	}
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok || typeSpec.Name.Name != name {
				continue
			}
			st, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				t.Fatalf("%s is not a struct", name)
			}
			return &structDef{
				pkgPath: "example.test/api/test",
				name:    name,
				node:    st,
				imports: parseImports(f),
			}
		}
	}
	t.Fatalf("struct %s not found", name)
	return nil
}
