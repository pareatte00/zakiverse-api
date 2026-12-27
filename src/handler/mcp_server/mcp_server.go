// Package mcpserver serves the admin MCP server (/mcp) and the OAuth
// endpoints AI clients use to connect it as one admin. These are protocol
// endpoints (MCP, RFC 6749/7591/8414/9728), not part of the documented API.
package mcpserver

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zakiverse/zakiverse-api/core/adminmcp"
	"github.com/zakiverse/zakiverse-api/docs"
	mcpoauth "github.com/zakiverse/zakiverse-api/src/service/mcp_oauth"
)

const (
	PathMCP                = "/mcp"
	PathRegister           = "/mcp/oauth/register"
	PathAuthorize          = "/mcp/oauth/authorize"
	PathToken              = "/mcp/oauth/token"
	PathResourceMetadata   = "/.well-known/oauth-protected-resource"
	PathAuthServerMetadata = "/.well-known/oauth-authorization-server"
)

// Headers copied onto the in-process API call, so rate limits and access logs
// see the AI client's address rather than an empty one.
var forwardHeaders = []string{"X-Forwarded-For", "X-Real-Ip", "X-Forwarded-Proto", "X-Locale"}

const sessionKey = "zakiverse_session"

type caller struct {
	session    mcpoauth.Session
	remoteAddr string
	forward    http.Header
	host       string
}

type Handler struct {
	oauth      *mcpoauth.Service
	streamable http.Handler
}

// environment labels replies with the deploy mode and the host the client
// connected to, e.g. "staging (api.example.com)".
func environment(deployMode, host string) string {
	if host == "" {
		return deployMode
	}
	if deployMode == "" {
		return host
	}
	return deployMode + " (" + host + ")"
}

// New builds the handlers. api is the API's own router: tool calls go into it
// in-process, through the same auth and permission checks as the dashboard.
func New(oauth *mcpoauth.Service, api http.Handler) (*Handler, error) {
	spec, err := adminmcp.ParseSpec(docs.OpenAPISpec)
	if err != nil {
		return nil, err
	}
	deployMode := oauth.DeployMode()
	server := adminmcp.NewServer(spec, func(_ context.Context, req *mcp.CallToolRequest) (*adminmcp.Client, error) {
		return clientFor(req, api, oauth)
	}, adminmcp.Options{Environment: deployMode, SiteURL: oauth.BackOfficeURL()})
	streamable := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{
		// Stateless: any API instance can answer any request.
		Stateless:    true,
		JSONResponse: true,
		// The rebinding guard is for unauthenticated local servers; this one is
		// public behind a bearer token, and the guard would refuse it behind a
		// proxy on the same host.
		DisableLocalhostProtection: true,
	})
	return &Handler{oauth: oauth, streamable: streamable}, nil
}

func clientFor(req *mcp.CallToolRequest, api http.Handler, oauth *mcpoauth.Service) (*adminmcp.Client, error) {
	if req == nil || req.Extra == nil || req.Extra.TokenInfo == nil {
		return nil, errors.New("not signed in")
	}
	c, ok := req.Extra.TokenInfo.Extra[sessionKey].(caller)
	if !ok {
		return nil, errors.New("not signed in")
	}
	transport := adminmcp.HandlerTransport{Handler: api, RemoteAddr: c.remoteAddr, Forward: c.forward}
	client := adminmcp.NewClient("http://zakiverse-api.internal", c.session.Auth, &http.Client{Transport: transport})
	client.Environment = environment(oauth.DeployMode(), c.host)
	client.Pending = oauth.PendingChanges(c.session.AccountID)
	return client, nil
}

// MCP serves /mcp. A missing or bad token gets a 401 pointing at the resource
// metadata, which is how a client discovers where to sign in.
func (h *Handler) MCP(w http.ResponseWriter, r *http.Request) {
	opts := &auth.RequireBearerTokenOptions{ResourceMetadataURL: baseURL(r) + PathResourceMetadata + PathMCP}
	auth.RequireBearerToken(h.verify, opts)(h.streamable).ServeHTTP(w, r)
}

func (h *Handler) verify(ctx context.Context, token string, r *http.Request) (*auth.TokenInfo, error) {
	session, err := h.oauth.Verify(ctx, token)
	if errors.Is(err, mcpoauth.ErrInvalidToken) {
		return nil, auth.ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	forward := http.Header{}
	for _, key := range forwardHeaders {
		if values := r.Header.Values(key); len(values) > 0 {
			forward[http.CanonicalHeaderKey(key)] = values
		}
	}
	return &auth.TokenInfo{
		UserID:     session.AccountID.String(),
		Expiration: session.ExpiresAt,
		Extra:      map[string]any{sessionKey: caller{session: session, remoteAddr: r.RemoteAddr, forward: forward, host: r.Host}},
	}, nil
}

// baseURL is this API's public origin as the client reached it.
func baseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = strings.ToLower(strings.TrimSpace(strings.Split(proto, ",")[0]))
	}
	return scheme + "://" + r.Host
}
