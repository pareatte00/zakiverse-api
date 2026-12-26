package main

import (
	"go/ast"
	"testing"
)

func TestNullableReferenceUsesAllOf(t *testing.T) {
	r := newTypeRegistry("example.test/api", t.TempDir())
	d := parseTestStruct(t, "package test\ntype Reward struct { Name string }", "Reward")
	r.structs[d.pkgPath+"."+d.name] = d
	s := r.fieldSchema(&ast.StarExpr{X: ast.NewIdent("Reward")}, d.imports, d.pkgPath)
	if !s.Nullable || s.Ref != "" || len(s.AllOf) != 1 || s.AllOf[0].Ref == "" {
		t.Fatalf("nullable reference %+v", s)
	}
}
