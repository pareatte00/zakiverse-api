package adminmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type testEnvelope struct {
	Payload json.RawMessage `json:"payload"`
	Meta    map[string]any  `json:"meta"`
	Note    string          `json:"mcp_note"`
}

func cardList(n int, urlLen int) string {
	items := make([]string, n)
	for i := range items {
		items[i] = fmt.Sprintf(`{"id":"card-%d","title_th":"เพลงไทย %d","artist":"band","audio_url":"https://r2/%s"}`, i, i, strings.Repeat("x", urlLen))
	}
	return `{"timestamp":"t","payload":[` + strings.Join(items, ",") + `],"meta":{"page":1,"total_items":` + fmt.Sprint(n) + `},"version":"v"}`
}

func decode(t *testing.T, out string) testEnvelope {
	t.Helper()
	var env testEnvelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("not valid JSON: %v\n%.300s", err, out)
	}
	return env
}

func TestShapeLeavesSmallBodyAlone(t *testing.T) {
	body := cardList(3, 10)
	if out := shapeBody(body, nil, maxReplyBytes); out != body {
		t.Fatalf("changed a body that fits:\n%s", out)
	}
}

func TestShapeKeepsAskedFieldsAndID(t *testing.T) {
	out := shapeBody(cardList(3, 10), []string{"artist", "title_th", "nope"}, maxReplyBytes)
	env := decode(t, out)
	var items []json.RawMessage
	if err := json.Unmarshal(env.Payload, &items); err != nil || len(items) != 3 {
		t.Fatalf("payload: %s", env.Payload)
	}
	if want := `{"id":"card-0","artist":"band","title_th":"เพลงไทย 0"}`; string(items[0]) != want {
		t.Fatalf("item = %s, want %s", items[0], want)
	}
	if !strings.Contains(env.Note, "nope") || env.Meta["total_items"] != float64(3) {
		t.Fatalf("note %q meta %v", env.Note, env.Meta)
	}
	if !strings.HasPrefix(out, `{"timestamp":"t","payload":`) {
		t.Fatalf("envelope order changed: %.60s", out)
	}
}

func TestShapeDropsWholeItemsWhenTooBig(t *testing.T) {
	body := cardList(100, 2500)
	out := shapeBody(body, nil, maxReplyBytes)
	if len(out) > maxReplyBytes {
		t.Fatalf("reply %d bytes, limit %d", len(out), maxReplyBytes)
	}
	env := decode(t, out)
	var items []map[string]any
	if err := json.Unmarshal(env.Payload, &items); err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 || len(items) >= 100 {
		t.Fatalf("kept %d items", len(items))
	}
	for i, item := range items {
		if item["id"] != fmt.Sprintf("card-%d", i) || len(item["audio_url"].(string)) != len("https://r2/")+2500 {
			t.Fatalf("item %d not whole: %v", i, item["id"])
		}
	}
	if !strings.Contains(env.Note, fmt.Sprintf("first %d of 100", len(items))) || env.Meta == nil {
		t.Fatalf("note %q meta %v", env.Note, env.Meta)
	}
}

func TestShapeShortensOneHugeItem(t *testing.T) {
	body := `{"payload":{"id":"x","lyric":"` + strings.Repeat("ก", 40_000) + `"}}`
	out := shapeBody(body, nil, maxReplyBytes)
	if len(out) > maxReplyBytes {
		t.Fatalf("reply %d bytes", len(out))
	}
	env := decode(t, out)
	var item map[string]string
	_ = json.Unmarshal(env.Payload, &item)
	if item["id"] != "x" || !strings.HasSuffix(item["lyric"], "…[shortened]") || !strings.Contains(env.Note, "shortened") {
		t.Fatalf("item %.80v note %q", item, env.Note)
	}
}

func TestShapeCutsPlainTextOnACharacter(t *testing.T) {
	body := strings.Repeat("ไทย", 30_000)
	out := shapeBody(body, nil, 1000)
	if !utf8.ValidString(out) || !strings.Contains(out, "cut at") {
		t.Fatalf("bad cut: %q", out[len(out)-80:])
	}
}

func TestAdminReadFieldsAndEnvironment(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(cardList(2, 10)))
	}))
	t.Cleanup(api.Close)
	client := &Client{baseURL: api.URL, auth: SystemAuth{AccessToken: "a", SystemKey: "k"}, http: api.Client(), Environment: "staging (api.test)"}
	server := NewServer(realSpec(t), StaticClient(client), Options{Environment: "staging"})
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

	if !strings.HasPrefix(session.InitializeResult().Instructions, "Environment: staging.") {
		t.Fatalf("instructions: %.80s", session.InitializeResult().Instructions)
	}
	_, text := callTool(t, session, toolRead, map[string]any{"operation_id": "AdminCardFindAll", "fields": []any{"artist"}})
	head, body, _ := strings.Cut(text, "\n")
	if head != "[staging (api.test)] HTTP 200 GET /v1/admin/card" {
		t.Fatalf("head: %q", head)
	}
	if !strings.Contains(body, `{"id":"card-1","artist":"band"}`) || strings.Contains(body, "audio_url") {
		t.Fatalf("body: %s", body)
	}
}
