package adminmcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type seenRequest struct {
	method, path, query, body string
	header                    http.Header
}

func connect(t *testing.T, status int) (*mcp.ClientSession, *Spec, *seenRequest) {
	t.Helper()
	s := realSpec(t)
	seen := &seenRequest{}
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*seen = seenRequest{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, string(body), r.Header.Clone()}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"payload":{"ok":true}}`))
	}))
	t.Cleanup(api.Close)

	client := &Client{baseURL: api.URL, auth: SystemAuth{AccessToken: "tok-1", SystemKey: "key-1"}, http: api.Client()}
	server := NewServer(s, StaticClient(client), Options{})
	serverT, clientT := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := server.Connect(ctx, serverT, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session, s, seen
}

func callTool(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) (*mcp.CallToolResult, string) {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	var text strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			text.WriteString(tc.Text)
		}
	}
	return res, text.String()
}

func firstOp(s *Spec, method string, withBody bool) *Operation {
	for _, o := range s.ordered {
		_, hasBody := o.raw["requestBody"]
		if o.Method == method && hasBody == withBody {
			return o
		}
	}
	return nil
}

func TestToolList(t *testing.T) {
	session, _, _ := connect(t, 200)
	list, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, tool := range list.Tools {
		names[tool.Name] = true
	}
	for _, want := range []string{toolSearch, toolDescribe, toolRead, toolWrite} {
		if !names[want] {
			t.Errorf("missing tool %s in %v", want, names)
		}
	}
}

func TestAdminReadSendsAuth(t *testing.T) {
	session, _, seen := connect(t, 200)
	res, text := callTool(t, session, toolRead, map[string]any{
		"operation_id": "AdminPackpoolFindAll",
		"query":        map[string]any{"page": 1, "page_size": 5},
	})
	if res.IsError || !strings.Contains(text, "HTTP 200") || !strings.Contains(text, `"ok":true`) {
		t.Fatalf("result: %s", text)
	}
	if seen.method != "GET" || seen.path != "/v1/admin/pack-pool" || seen.query != "page=1&page_size=5" {
		t.Fatalf("request: %+v", seen)
	}
	if seen.header.Get("Authorization") != "Bearer tok-1" || seen.header.Get("X-System-Key") != "key-1" {
		t.Fatalf("auth headers: %v", seen.header)
	}
}

func TestAdminReadRefusesWrites(t *testing.T) {
	session, s, seen := connect(t, 200)
	put := firstOp(s, "PUT", true)
	res, text := callTool(t, session, toolRead, map[string]any{"operation_id": put.ID})
	if !res.IsError || !strings.Contains(text, toolWrite) || seen.method != "" {
		t.Fatalf("expected refusal without a request, got %q (request %+v)", text, seen)
	}
}

func TestAdminWriteSendsJSONBody(t *testing.T) {
	session, s, seen := connect(t, 200)
	put := firstOp(s, "PUT", true)
	params := map[string]any{}
	for _, name := range pathParamNames(put.Path) {
		params[name] = "x"
	}
	res, text := callTool(t, session, toolWrite, map[string]any{
		"operation_id": put.ID,
		"path_params":  params,
		"body":         map[string]any{"name": "new"},
	})
	if res.IsError {
		t.Fatalf("result: %s", text)
	}
	if seen.method != "PUT" || seen.header.Get("Content-Type") != "application/json" {
		t.Fatalf("request: %+v", seen)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(seen.body), &body); err != nil || body["name"] != "new" {
		t.Fatalf("body: %s", seen.body)
	}
}

func TestAPIErrorIsToolError(t *testing.T) {
	session, _, _ := connect(t, 403)
	res, text := callTool(t, session, toolRead, map[string]any{
		"operation_id": "AdminCardFindOneById",
		"path_params":  map[string]any{"id": "x"},
	})
	if !res.IsError || !strings.Contains(text, "HTTP 403") {
		t.Fatalf("result: %s", text)
	}
}

func TestUnknownOperation(t *testing.T) {
	session, _, _ := connect(t, 200)
	res, text := callTool(t, session, toolDescribe, map[string]any{"operation_id": "AccountMe"})
	if !res.IsError || !strings.Contains(text, "unknown admin operation_id") {
		t.Fatalf("non-admin operation should be unknown: %s", text)
	}
}

func TestSearchToolListsDomains(t *testing.T) {
	session, _, _ := connect(t, 200)
	_, text := callTool(t, session, toolSearch, map[string]any{})
	if !strings.Contains(text, `"domains"`) || !strings.Contains(text, `"Card"`) {
		t.Fatalf("domain list: %s", text)
	}
}
