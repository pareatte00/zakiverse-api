package mcpserver

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strings"

	mcpoauth "github.com/zakiverse/zakiverse-api/src/service/mcp_oauth"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeOAuthError(w http.ResponseWriter, err *mcpoauth.OAuthError) {
	writeJSON(w, err.Status, err)
}

// ResourceMetadata is RFC 9728 protected resource metadata for /mcp.
func (h *Handler) ResourceMetadata(w http.ResponseWriter, r *http.Request) {
	base := baseURL(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"resource":                 base + PathMCP,
		"authorization_servers":    []string{base},
		"bearer_methods_supported": []string{"header"},
		"resource_name":            "Zakiverse admin API",
	})
}

// AuthServerMetadata is RFC 8414 authorization server metadata.
func (h *Handler) AuthServerMetadata(w http.ResponseWriter, r *http.Request) {
	base := baseURL(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer":                                base,
		"authorization_endpoint":                base + PathAuthorize,
		"token_endpoint":                        base + PathToken,
		"registration_endpoint":                 base + PathRegister,
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":      []string{"S256"},
		"token_endpoint_auth_methods_supported": []string{"none"},
	})
}

type registerRequest struct {
	ClientName   string   `json:"client_name"`
	RedirectURIs []string `json:"redirect_uris"`
}

// Register is RFC 7591 dynamic client registration. Every client is public
// (token_endpoint_auth_method "none"); PKCE protects the code instead.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeOAuthError(w, &mcpoauth.OAuthError{Status: http.StatusBadRequest, Code: "invalid_client_metadata", Description: "body must be JSON client metadata"})
		return
	}
	client, oerr := h.oauth.Register(r.Context(), mcpoauth.RegisterParam{ClientName: req.ClientName, RedirectURIs: req.RedirectURIs})
	if oerr != nil {
		writeOAuthError(w, oerr)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"client_id":                  client.ClientID,
		"client_id_issued_at":        client.IssuedAt.Unix(),
		"client_name":                client.ClientName,
		"redirect_uris":              client.RedirectURIs,
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
	})
}

// Authorize validates the request and sends the admin to the dashboard to approve it.
func (h *Handler) Authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	result := h.oauth.Authorize(r.Context(), mcpoauth.AuthorizeParam{
		ResponseType:        q.Get("response_type"),
		ClientID:            q.Get("client_id"),
		RedirectURI:         q.Get("redirect_uri"),
		CodeChallenge:       q.Get("code_challenge"),
		CodeChallengeMethod: q.Get("code_challenge_method"),
		State:               q.Get("state"),
		Resource:            q.Get("resource"),
	})
	if result.Fatal != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(result.Fatal.Status)
		_ = errorPage.Execute(w, result.Fatal)
		return
	}
	http.Redirect(w, r, result.Location, http.StatusFound)
}

var errorPage = template.Must(template.New("error").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Cannot connect</title>
<style>body{font-family:system-ui,sans-serif;display:grid;place-items:center;min-height:100vh;margin:0;padding:0 16px}main{max-width:28rem}</style></head>
<body><main><h1>Cannot connect to Zakiverse</h1><p>{{.Description}}</p><p>Start again from your AI client.</p></main></body></html>`))

// Token is the token endpoint: authorization_code and refresh_token grants.
func (h *Handler) Token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, &mcpoauth.OAuthError{Status: http.StatusBadRequest, Code: "invalid_request", Description: "body must be form-encoded"})
		return
	}
	form := r.PostForm
	clientID := form.Get("client_id")
	// A client that still sends HTTP Basic credentials is accepted by its id; there is no secret to check.
	if id, _, ok := r.BasicAuth(); ok && clientID == "" {
		clientID = id
	}
	result, oerr := h.oauth.Token(r.Context(), mcpoauth.TokenParam{
		GrantType:    form.Get("grant_type"),
		Code:         form.Get("code"),
		RedirectURI:  form.Get("redirect_uri"),
		ClientID:     strings.TrimSpace(clientID),
		CodeVerifier: form.Get("code_verifier"),
		RefreshToken: form.Get("refresh_token"),
		Resource:     form.Get("resource"),
	})
	if oerr != nil {
		writeOAuthError(w, oerr)
		return
	}
	writeJSON(w, http.StatusOK, result)
}
