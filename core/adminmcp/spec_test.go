package adminmcp

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// sentHeaders are the headers the MCP client sets itself or that are optional for every route.
var sentHeaders = map[string]bool{"X-Locale": true, "X-System-Key": true, "Authorization": true}

// TestEveryAdminRouteFitsTheMCP fails when a new admin route has a shape the MCP tools (core/adminmcp) cannot call.
func TestEveryAdminRouteFitsTheMCP(t *testing.T) {
	s := realSpec(t)
	for _, o := range s.ordered {
		key := o.Method + " " + o.Path
		if rb, ok := o.raw["requestBody"].(map[string]any); ok {
			content, _ := rb["content"].(map[string]any)
			for media := range content {
				switch {
				case media == "application/json":
				default:
					t.Errorf("%s (%s) takes %s; admin_save_changes only sends JSON. Update core/adminmcp, then docs/admin_mcp.md", o.ID, key, media)
				}
			}
			if o.Method == "GET" {
				t.Errorf("%s (%s) is a GET with a body; admin_read sends none", o.ID, key)
			}
		}
		params, _ := o.raw["parameters"].([]any)
		for _, p := range params {
			pm, _ := p.(map[string]any)
			if pm["in"] == "header" && !sentHeaders[fmt.Sprint(pm["name"])] && pm["required"] == true {
				t.Errorf("%s (%s) needs header %v, which the MCP does not send", o.ID, key, pm["name"])
			}
			if pm["in"] == "cookie" {
				t.Errorf("%s (%s) reads cookie %v, which the MCP does not send", o.ID, key, pm["name"])
			}
		}
	}
}

func realSpec(t *testing.T) *Spec {
	t.Helper()
	s, err := LoadSpec("../../docs/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSpecIndexesOnlyAdminRoutes(t *testing.T) {
	s := realSpec(t)
	if len(s.ops) < 30 {
		t.Fatalf("expected the full admin surface, got %d operations", len(s.ops))
	}
	for _, o := range s.ordered {
		if !strings.HasPrefix(o.Path, adminPathPrefix) || !strings.HasPrefix(o.Tag, "Admin") {
			t.Errorf("non-admin operation indexed: %s %s %s (%s)", o.ID, o.Method, o.Path, o.Tag)
		}
	}
}

func TestDescribeEveryRoute(t *testing.T) {
	s := realSpec(t)
	for _, o := range s.ordered {
		doc := s.Describe(o)
		if _, err := json.Marshal(doc); err != nil {
			t.Fatalf("%s: describe does not marshal: %v", o.ID, err)
		}
		for _, name := range pathParamNames(o.Path) {
			if !hasParam(doc.Params, name, "path") {
				t.Errorf("%s: path placeholder {%s} missing from params", o.ID, name)
			}
		}
	}
}

func TestDescribeCardList(t *testing.T) {
	s := realSpec(t)
	o, err := s.Lookup("AdminCardFindOneById")
	if err != nil {
		t.Fatal(err)
	}
	doc := s.Describe(o)
	if doc.Tool != toolRead || doc.Domain != "Card" {
		t.Fatalf("tool=%s domain=%s", doc.Tool, doc.Domain)
	}
	if !hasParam(doc.Params, "id", "path") || hasParam(doc.Params, "X-System-Key", "header") {
		t.Fatalf("params: %+v", doc.Params)
	}
	if !contains(doc.ErrorCodes, "AUTH-001") {
		t.Fatalf("error codes: %v", doc.ErrorCodes)
	}
	body, _ := json.Marshal(doc.Response)
	if !strings.Contains(string(body), "payload") || strings.Contains(string(body), "#/components") {
		t.Fatalf("response not unwrapped/inlined: %s", body)
	}
}

func TestConnectRoutesAreHidden(t *testing.T) {
	s := realSpec(t)
	for _, o := range s.ordered {
		if strings.HasPrefix(o.Path, connectPathPrefix) {
			t.Errorf("%s %s must not be reachable by an AI", o.Method, o.Path)
		}
	}
}

func TestSearch(t *testing.T) {
	s := realSpec(t)
	hits := s.Search("card tag", "", 10)
	if !containsID(hits, "AdminCardtagCreateOne") {
		t.Fatalf("card tag: %+v", hits)
	}
	for _, h := range s.Search("pack", "DELETE", 0) {
		if h.Method != "DELETE" {
			t.Fatalf("method filter leaked %s", h.Method)
		}
	}
	// Request field names are searchable, so a field nobody put in a summary still finds its routes.
	if hits := s.Search("rotation_interval", "", 5); !containsID(hits, "AdminPackpoolUpdateOne") {
		t.Fatalf("rotation_interval: %+v", hits)
	}
	if hits := s.Search("zzz-no-such-thing", "", 10); len(hits) != 0 {
		t.Fatalf("expected no hits, got %+v", hits)
	}
}

func TestFillPath(t *testing.T) {
	got, err := fillPath("/v1/admin/account/{id}/card", map[string]string{"id": "a b/c"})
	if err != nil || got != "/v1/admin/account/a%20b%2Fc/card" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := fillPath("/v1/admin/account/{id}", nil); err == nil {
		t.Fatal("expected missing param error")
	}
}

func TestEncodeQuery(t *testing.T) {
	got, err := encodeQuery(map[string]any{"tag_id": []any{"a", "b"}, "page": float64(2), "x": nil})
	if err != nil || got != "page=2&tag_id=a&tag_id=b" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := encodeQuery(map[string]any{"bad": map[string]any{}}); err == nil {
		t.Fatal("expected error for object value")
	}
}

func pathParamNames(path string) []string {
	var names []string
	for _, part := range strings.Split(path, "/") {
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			names = append(names, part[1:len(part)-1])
		}
	}
	return names
}

func hasParam(params []paramDoc, name, in string) bool {
	for _, p := range params {
		if p.Name == name && p.In == in {
			return true
		}
	}
	return false
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func containsID(hits []routeSummary, id string) bool {
	for _, h := range hits {
		if h.OperationID == id {
			return true
		}
	}
	return false
}
