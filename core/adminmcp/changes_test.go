package adminmcp

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type memoryStore map[string][]byte

func (m memoryStore) Put(_ context.Context, data []byte) (string, time.Time, error) {
	m["change-1"] = data
	return "change-1", time.Now().Add(time.Hour), nil
}

func (m memoryStore) Take(_ context.Context, id string) ([]byte, bool, error) {
	data, ok := m[id]
	delete(m, id)
	return data, ok, nil
}

type fakeAPI struct {
	card       string
	failWrites bool
	writes     []string
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		if f.card == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"payload":` + f.card + `}`))
		return
	}
	body, _ := io.ReadAll(r.Body)
	f.writes = append(f.writes, r.Method+" "+r.URL.Path+" "+string(body))
	if f.failWrites {
		w.WriteHeader(http.StatusConflict)
	}
	_, _ = w.Write([]byte(`{"payload":null}`))
}

func connectAPI(t *testing.T, api *fakeAPI) *mcp.ClientSession {
	t.Helper()
	host := httptest.NewServer(api)
	t.Cleanup(host.Close)
	client := &Client{baseURL: host.URL, auth: SystemAuth{}, http: host.Client(), Pending: memoryStore{}}
	serverT, clientT := mcp.NewInMemoryTransports()
	if _, err := NewServer(realSpec(t), StaticClient(client), Options{}).Connect(context.Background(), serverT, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(context.Background(), clientT, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func updateCard(body map[string]any) map[string]any {
	return map[string]any{"operation_id": "AdminCardUpdateOne", "path_params": map[string]any{"id": "x"}, "body": body}
}

func prepareArgs(changes ...any) map[string]any { return map[string]any{"changes": changes} }

const gon = `{"id":"x","name":"Gon","rarity":"rare","image":"i"}`

func TestPrepareShowsTheDifferenceAndSavesNothing(t *testing.T) {
	api := &fakeAPI{card: gon}
	session := connectAPI(t, api)
	res, text := callTool(t, session, toolPrepare, prepareArgs(
		updateCard(map[string]any{"rarity": "epic", "name": "Gon"}),
		map[string]any{"operation_id": "AdminCardDeleteOne", "path_params": map[string]any{"id": "x"}},
	))
	if res.IsError || len(api.writes) != 0 {
		t.Fatalf("writes %v, result: %s", api.writes, text)
	}
	var reply struct {
		Status   string          `json:"status"`
		ChangeID string          `json:"change_id"`
		Changes  []changePreview `json:"changes"`
	}
	if err := json.Unmarshal([]byte(text), &reply); err != nil {
		t.Fatalf("%v: %s", err, text)
	}
	if reply.Status != "NOT SAVED" || reply.ChangeID == "" || len(reply.Changes) != 2 {
		t.Fatalf("reply: %s", text)
	}
	if fields := reply.Changes[0].Fields; len(fields) != 1 || fields["rarity"] != (fieldChange{"rare", "epic"}) {
		t.Errorf("fields: %v", fields)
	}
	if !reply.Changes[1].Deletes {
		t.Errorf("delete: %+v", reply.Changes[1])
	}
}

func TestSaveRunsOnce(t *testing.T) {
	api := &fakeAPI{card: gon}
	session := connectAPI(t, api)
	callTool(t, session, toolPrepare, prepareArgs(updateCard(map[string]any{"rarity": "epic"}), updateCard(map[string]any{"name": "G"})))
	res, text := callTool(t, session, toolSave, map[string]any{"change_id": "change-1"})
	if res.IsError || len(api.writes) != 2 || api.writes[0] != `PUT /v1/admin/card/x {"rarity":"epic"}` {
		t.Fatalf("writes %v, result: %s", api.writes, text)
	}
	if res, _ := callTool(t, session, toolSave, map[string]any{"change_id": "change-1"}); !res.IsError || len(api.writes) != 2 {
		t.Fatalf("a second save must do nothing, writes %v", api.writes)
	}
}

func TestSaveRefusesAnItemEditedSincePreview(t *testing.T) {
	api := &fakeAPI{card: gon}
	session := connectAPI(t, api)
	callTool(t, session, toolPrepare, prepareArgs(updateCard(map[string]any{"rarity": "epic"})))
	api.card = strings.Replace(gon, "rare", "common", 1)
	res, text := callTool(t, session, toolSave, map[string]any{"change_id": "change-1"})
	if !res.IsError || !strings.Contains(text, "nothing was saved") || len(api.writes) != 0 {
		t.Fatalf("writes %v, result: %s", api.writes, text)
	}
}

func TestSaveStopsAtTheFirstFailure(t *testing.T) {
	api := &fakeAPI{card: gon, failWrites: true}
	session := connectAPI(t, api)
	callTool(t, session, toolPrepare, prepareArgs(updateCard(map[string]any{"rarity": "epic"}), updateCard(map[string]any{"name": "G"})))
	res, text := callTool(t, session, toolSave, map[string]any{"change_id": "change-1"})
	if !res.IsError || len(api.writes) != 1 || !strings.Contains(text, "Change 1 of 2 failed. 0 saved before it") {
		t.Fatalf("writes %v, result: %s", api.writes, text)
	}
}

func TestPrepareRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		card   string
		change map[string]any
		want   string
	}{
		"unknown field":  {gon, updateCard(map[string]any{"rarty": "epic"}), `no body field "rarty"`},
		"missing item":   {"", updateCard(map[string]any{"rarity": "epic"}), "HTTP 404"},
		"a read route":   {gon, map[string]any{"operation_id": "AdminCardFindAll"}, toolRead},
		"missing id":     {gon, map[string]any{"operation_id": "AdminCardDeleteOne"}, `missing path param "id"`},
		"body not a map": {gon, map[string]any{"operation_id": "AdminCardtagCreateOne", "body": "x"}, "JSON object"},
	} {
		t.Run(name, func(t *testing.T) {
			session := connectAPI(t, &fakeAPI{card: tc.card})
			res, text := callTool(t, session, toolPrepare, prepareArgs(tc.change))
			if !res.IsError || !strings.Contains(text, tc.want) {
				t.Fatalf("want %q, got %s", tc.want, text)
			}
		})
	}
}
