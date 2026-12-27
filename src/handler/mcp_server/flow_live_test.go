package mcpserver

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/repository"
	mcpoauth "github.com/zakiverse/zakiverse-api/src/service/mcp_oauth"
	jwtutil "github.com/zakiverse/zakiverse-api/util/jwt"
)

const claudeCallback = "https://claude.ai/api/mcp/auth_callback"

// TestRemoteConnectFlow drives the whole connect flow against a migrated,
// throwaway database: register, authorize, approve, token, MCP calls, refresh,
// disconnect. Set MCP_OAUTH_TEST_DSN to run it.
func TestRemoteConnectFlow(t *testing.T) {
	dsn := os.Getenv("MCP_OAUTH_TEST_DSN")
	if dsn == "" {
		t.Skip("isolated test database required (MCP_OAUTH_TEST_DSN)")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()

	var accountID uuid.UUID
	name := "mcp" + uuid.NewString()[:8]
	if err := db.QueryRowContext(ctx, `INSERT INTO account (firebase_uid, username, email) VALUES ($1, $1, $2) RETURNING id`,
		name, name+"@example.test").Scan(&accountID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM account WHERE id = $1`, accountID) })

	var mu sync.Mutex
	var apiCalls []*http.Request
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		apiCalls = append(apiCalls, r.Clone(context.Background()))
		mu.Unlock()
		_, _ = w.Write([]byte(`{"payload":{"ok":true}}`))
	})

	conf := config.ConfigConstant{}
	conf.Application.BackOfficeUrl = "https://bo.example/"
	credential := config.ConfigCredential{JwtSecret: "test-secret", SystemServiceKey: "test-key"}
	svc := mcpoauth.New(mcpoauth.Dependency{
		Config:     conf,
		Credential: credential,
		Repository: repository.New(repository.Dependency{Config: conf, Database: db}),
	})
	h, err := New(svc, api)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc(PathMCP, h.MCP)
	mux.HandleFunc(PathRegister, h.Register)
	mux.HandleFunc(PathAuthorize, h.Authorize)
	mux.HandleFunc(PathToken, h.Token)
	mux.HandleFunc(PathResourceMetadata+PathMCP, h.ResourceMetadata)
	mux.HandleFunc(PathAuthServerMetadata, h.AuthServerMetadata)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	noRedirect := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	// 1. Unauthenticated /mcp points at the metadata.
	resp := do(t, noRedirect, http.MethodPost, srv.URL+PathMCP, "", nil)
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(resp.Header.Get("WWW-Authenticate"), PathResourceMetadata+PathMCP) {
		t.Fatalf("unauthenticated /mcp: %d %q", resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
	}
	var asMeta map[string]any
	readJSON(t, do(t, noRedirect, http.MethodGet, srv.URL+PathAuthServerMetadata, "", nil), &asMeta)
	if asMeta["token_endpoint"] != srv.URL+PathToken {
		t.Fatalf("metadata: %v", asMeta)
	}

	// 2. Registration takes only allowlisted callbacks.
	if resp := do(t, noRedirect, http.MethodPost, srv.URL+PathRegister, `{"redirect_uris":["https://evil.example/cb"]}`, nil); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("evil redirect registered: %d", resp.StatusCode)
	}
	var reg map[string]any
	readJSON(t, do(t, noRedirect, http.MethodPost, srv.URL+PathRegister, `{"client_name":"Claude","redirect_uris":["`+claudeCallback+`"]}`, nil), &reg)
	clientID, _ := reg["client_id"].(string)

	// 3. Authorize sends the admin to the back office.
	verifier := strings.Repeat("x", 64)
	sum := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"response_type": {"code"}, "client_id": {clientID}, "redirect_uri": {claudeCallback},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}, "state": {"st-1"},
	}
	resp = do(t, noRedirect, http.MethodGet, srv.URL+PathAuthorize+"?"+q.Encode(), "", nil)
	location := resp.Header.Get("Location")
	if resp.StatusCode != http.StatusFound || !strings.HasPrefix(location, "https://bo.example/admin/connect-mcp?request=") {
		t.Fatalf("authorize: %d %q", resp.StatusCode, location)
	}
	requestID := uuid.MustParse(strings.TrimPrefix(location, "https://bo.example/admin/connect-mcp?request="))

	req, codeErr := svc.FindRequest(ctx, requestID)
	if !codeErr.OK() || req.ClientName != "Claude" || !strings.Contains(req.DenyURL, "error=access_denied") || !strings.Contains(req.DenyURL, "state=st-1") {
		t.Fatalf("find request: %+v %v", req, codeErr)
	}

	// 4. Approval works once.
	redirect, codeErr := svc.Approve(ctx, requestID, accountID)
	if !codeErr.OK() || !strings.HasPrefix(redirect, claudeCallback+"?") {
		t.Fatalf("approve: %q %v", redirect, codeErr)
	}
	if _, codeErr := svc.Approve(ctx, requestID, accountID); codeErr.Code() != code.McpRequestNotFound {
		t.Fatalf("second approval: %v", codeErr.Code())
	}
	back, _ := url.Parse(redirect)
	authCode := back.Query().Get("code")
	if back.Query().Get("state") != "st-1" || authCode == "" {
		t.Fatalf("redirect: %s", redirect)
	}

	// 5. The code needs the PKCE verifier and works once.
	exchange := func(form url.Values) (*http.Response, map[string]any) {
		resp := do(t, noRedirect, http.MethodPost, srv.URL+PathToken, form.Encode(), map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
		var out map[string]any
		readJSON(t, resp, &out)
		return resp, out
	}
	codeForm := url.Values{"grant_type": {"authorization_code"}, "code": {authCode}, "client_id": {clientID}, "redirect_uri": {claudeCallback}}
	wrong := url.Values{}
	for k, v := range codeForm {
		wrong[k] = v
	}
	wrong.Set("code_verifier", strings.Repeat("y", 64))
	if resp, out := exchange(wrong); resp.StatusCode != http.StatusBadRequest || out["error"] != "invalid_grant" {
		t.Fatalf("wrong verifier: %d %v", resp.StatusCode, out)
	}
	codeForm.Set("code_verifier", verifier)
	resp, tokens := exchange(codeForm)
	access, _ := tokens["access_token"].(string)
	refresh, _ := tokens["refresh_token"].(string)
	if resp.StatusCode != http.StatusOK || access == "" || refresh == "" {
		t.Fatalf("token: %d %v", resp.StatusCode, tokens)
	}
	if resp, _ := exchange(codeForm); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("code reused: %d", resp.StatusCode)
	}

	// 6. MCP calls run as the admin, in-process.
	session := connectMCP(t, srv.URL+PathMCP, access)
	tools, err := session.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 5 {
		t.Fatalf("tools: %v %v", tools, err)
	}
	res, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "admin_read", Arguments: map[string]any{"operation_id": "AdminMCPFindConnections"}})
	if err != nil || !res.IsError {
		t.Fatalf("connect routes must stay hidden from the AI: %v %v", res, err)
	}
	res, err = session.CallTool(ctx, &mcp.CallToolParams{Name: "admin_read", Arguments: map[string]any{"operation_id": "AdminCardFindAll"}})
	if err != nil || res.IsError {
		t.Fatalf("admin_read: %v %v", res, err)
	}
	mu.Lock()
	lastCall := apiCalls[len(apiCalls)-1]
	mu.Unlock()
	claims, err := jwtutil.Parse(strings.TrimPrefix(lastCall.Header.Get("Authorization"), "Bearer "), credential.JwtSecret)
	if err != nil || claims.AccountId != accountID {
		t.Fatalf("API token: %+v %v", claims, err)
	}
	if lastCall.Method != http.MethodGet || lastCall.URL.Path != "/v1/admin/card" ||
		lastCall.Header.Get("X-System-Key") != credential.SystemServiceKey || !strings.HasPrefix(lastCall.RemoteAddr, "127.0.0.1:") {
		t.Fatalf("API call: %s %s from %s", lastCall.Method, lastCall.URL, lastCall.RemoteAddr)
	}
	_ = session.Close()

	// 7. Refresh rotates both tokens; the old ones stop working.
	resp, rotated := exchange(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}, "client_id": {clientID}})
	newAccess, _ := rotated["access_token"].(string)
	if resp.StatusCode != http.StatusOK || newAccess == "" || newAccess == access {
		t.Fatalf("refresh: %d %v", resp.StatusCode, rotated)
	}
	if resp, _ := exchange(url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refresh}}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("old refresh token still works: %d", resp.StatusCode)
	}
	if resp := do(t, noRedirect, http.MethodPost, srv.URL+PathMCP, `{}`, map[string]string{"Authorization": "Bearer " + access}); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old access token still works: %d", resp.StatusCode)
	}

	// 8. The admin sees and disconnects the connection.
	conns, codeErr := svc.FindConnections(ctx, accountID)
	if !codeErr.OK() || len(conns) != 1 || conns[0].ClientName != "Claude" {
		t.Fatalf("connections: %+v %v", conns, codeErr)
	}
	if codeErr := svc.Disconnect(ctx, conns[0].ID, uuid.New()); codeErr.Code() != code.McpConnectionNotFound {
		t.Fatalf("someone else disconnected it: %v", codeErr.Code())
	}
	if codeErr := svc.Disconnect(ctx, conns[0].ID, accountID); !codeErr.OK() {
		t.Fatal(codeErr)
	}
	if resp := do(t, noRedirect, http.MethodPost, srv.URL+PathMCP, `{}`, map[string]string{"Authorization": "Bearer " + newAccess}); resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("disconnected token still works: %d", resp.StatusCode)
	}

	// 9. An approved client can come back later; one never approved is dropped.
	readJSON(t, do(t, noRedirect, http.MethodPost, srv.URL+PathRegister, `{"redirect_uris":["`+claudeCallback+`"]}`, nil), &reg)
	neverApproved, _ := reg["client_id"].(string)
	if _, err := db.ExecContext(ctx, `UPDATE mcp_client SET created_at = NOW() - INTERVAL '60 days' WHERE id IN ($1, $2)`, clientID, neverApproved); err != nil {
		t.Fatal(err)
	}
	do(t, noRedirect, http.MethodPost, srv.URL+PathRegister, `{"redirect_uris":["`+claudeCallback+`"]}`, nil)
	for id, want := range map[string]int{clientID: http.StatusFound, neverApproved: http.StatusBadRequest} {
		q.Set("client_id", id)
		if resp := do(t, noRedirect, http.MethodGet, srv.URL+PathAuthorize+"?"+q.Encode(), "", nil); resp.StatusCode != want {
			t.Fatalf("authorize after the clean-up: %d, want %d", resp.StatusCode, want)
		}
	}
}

func do(t *testing.T, client *http.Client, method, target, body string, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, target, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" && headers["Content-Type"] == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func readJSON(t *testing.T, resp *http.Response, v any) {
	t.Helper()
	data, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("HTTP %d, not JSON: %s", resp.StatusCode, data)
	}
}

type bearer struct{ token string }

func (b bearer) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(req)
}

func connectMCP(t *testing.T, endpoint, token string) *mcp.ClientSession {
	t.Helper()
	transport := &mcp.StreamableClientTransport{Endpoint: endpoint, HTTPClient: &http.Client{Transport: bearer{token}}}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(context.Background(), transport, nil)
	if err != nil {
		t.Fatal(fmt.Errorf("connect: %w", err))
	}
	return session
}
