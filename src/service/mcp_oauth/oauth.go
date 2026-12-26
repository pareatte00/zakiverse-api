package mcpoauth

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
	mcpoauthrepo "github.com/zakiverse/zakiverse-api/src/repository/mcp_oauth"
)

// OAuthError is an RFC 6749 error, written as {"error", "error_description"}.
type OAuthError struct {
	Status      int    `json:"-"`
	Code        string `json:"error"`
	Description string `json:"error_description,omitempty"`
}

func (e *OAuthError) Error() string { return e.Code + ": " + e.Description }

func oauthErr(status int, code, description string) *OAuthError {
	return &OAuthError{Status: status, Code: code, Description: description}
}

func serverErr(err error) *OAuthError {
	logger.Error("mcp oauth", logger.Field(cst.LoggerKeyError, err))
	return oauthErr(http.StatusInternalServerError, "server_error", "internal error")
}

type RegisterParam struct {
	ClientName   string
	RedirectURIs []string
}

type RegisteredClient struct {
	ClientID     string
	ClientName   string
	RedirectURIs []string
	IssuedAt     time.Time
}

// Register is RFC 7591 dynamic client registration. Anyone may register, but
// only for allowlisted redirect URIs; approval in the dashboard is the gate.
func (s *Service) Register(ctx context.Context, param RegisterParam) (RegisteredClient, *OAuthError) {
	if len(param.RedirectURIs) == 0 || len(param.RedirectURIs) > 10 {
		return RegisteredClient{}, oauthErr(http.StatusBadRequest, "invalid_redirect_uri", "give 1 to 10 redirect_uris")
	}
	for _, uri := range param.RedirectURIs {
		if !redirectAllowed(uri) {
			return RegisteredClient{}, oauthErr(http.StatusBadRequest, "invalid_redirect_uri", "redirect URI not allowed: "+uri)
		}
	}
	name := cleanClientName(param.ClientName)
	if err := s.repository.McpOAuth.DeleteUnusedClients(ctx, s.now().Add(-unusedClientTTL)); err != nil {
		return RegisteredClient{}, serverErr(err)
	}
	client, err := s.repository.McpOAuth.CreateClient(ctx, name, param.RedirectURIs)
	if err != nil {
		return RegisteredClient{}, serverErr(err)
	}
	return RegisteredClient{ClientID: client.ID.String(), ClientName: client.Name, RedirectURIs: client.RedirectUris, IssuedAt: client.CreatedAt}, nil
}

// cleanClientName keeps the first 100 characters. Postgres text holds neither NUL
// nor half a character.
func cleanClientName(name string) string {
	name = strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(name, ""), "\x00", ""))
	if runes := []rune(name); len(runes) > 100 {
		name = strings.TrimSpace(string(runes[:100]))
	}
	return name
}

func storable(text string) bool {
	return utf8.ValidString(text) && !strings.Contains(text, "\x00")
}

type AuthorizeParam struct {
	ResponseType        string
	ClientID            string
	RedirectURI         string
	CodeChallenge       string
	CodeChallengeMethod string
	State               string
	Resource            string
}

// AuthorizeResult says where to send the browser. When Fatal is set the client
// or redirect URI could not be trusted, so the error is shown, not redirected.
type AuthorizeResult struct {
	Location string
	Fatal    *OAuthError
}

func (s *Service) Authorize(ctx context.Context, param AuthorizeParam) AuthorizeResult {
	clientID, err := uuid.Parse(param.ClientID)
	if err != nil {
		return AuthorizeResult{Fatal: oauthErr(http.StatusBadRequest, "invalid_client", "unknown client_id")}
	}
	client, found, err := s.repository.McpOAuth.FindClient(ctx, clientID)
	if err != nil {
		return AuthorizeResult{Fatal: serverErr(err)}
	}
	if !found {
		return AuthorizeResult{Fatal: oauthErr(http.StatusBadRequest, "invalid_client", "unknown client_id; register again")}
	}
	redirectURI := param.RedirectURI
	if redirectURI == "" && len(client.RedirectUris) == 1 {
		redirectURI = client.RedirectUris[0]
	}
	if !redirectRegistered(client.RedirectUris, redirectURI) || !redirectAllowed(redirectURI) {
		return AuthorizeResult{Fatal: oauthErr(http.StatusBadRequest, "invalid_request", "redirect_uri is not registered for this client")}
	}

	fail := func(code, description string) AuthorizeResult {
		return AuthorizeResult{Location: errorRedirect(redirectURI, param.State, code, description)}
	}
	if param.ResponseType != "code" {
		return fail("unsupported_response_type", "only response_type=code is supported")
	}
	if param.CodeChallenge == "" || param.CodeChallengeMethod != "S256" {
		return fail("invalid_request", "PKCE with code_challenge_method=S256 is required")
	}
	if len(param.CodeChallenge) != 43 || len(param.State) > 1024 || len(param.Resource) > 2048 ||
		!storable(param.CodeChallenge) || !storable(param.State) || !storable(param.Resource) {
		return fail("invalid_request", "malformed code_challenge, state or resource")
	}

	now := s.now()
	if err := s.repository.McpOAuth.DeleteExpiredGrants(ctx, now); err != nil {
		return AuthorizeResult{Fatal: serverErr(err)}
	}
	id, err := s.repository.McpOAuth.CreateGrant(ctx, mcpoauthrepo.CreateGrantParam{
		ClientID:         client.ID,
		RedirectURI:      redirectURI,
		CodeChallenge:    param.CodeChallenge,
		State:            param.State,
		Resource:         param.Resource,
		RequestExpiresAt: now.Add(requestTTL),
	})
	if err != nil {
		return AuthorizeResult{Fatal: serverErr(err)}
	}
	return AuthorizeResult{Location: s.backOfficeURL + "/admin/connect-mcp?request=" + id.String()}
}

func errorRedirect(redirectURI, state, code, description string) string {
	return withQuery(redirectURI, url.Values{"error": {code}, "error_description": {description}}, state)
}

func withQuery(redirectURI string, values url.Values, state string) string {
	if state != "" {
		values.Set("state", state)
	}
	u, err := url.Parse(redirectURI)
	if err != nil {
		return redirectURI
	}
	q := u.Query()
	for k, v := range values {
		q[k] = v
	}
	u.RawQuery = q.Encode()
	return u.String()
}

type TokenParam struct {
	GrantType    string
	Code         string
	RedirectURI  string
	ClientID     string
	CodeVerifier string
	RefreshToken string
	Resource     string
}

type TokenResult struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

func (s *Service) Token(ctx context.Context, param TokenParam) (TokenResult, *OAuthError) {
	switch param.GrantType {
	case "authorization_code":
		return s.redeemCode(ctx, param)
	case "refresh_token":
		return s.refresh(ctx, param)
	default:
		return TokenResult{}, oauthErr(http.StatusBadRequest, "unsupported_grant_type", "use authorization_code or refresh_token")
	}
}

func invalidGrant(description string) *OAuthError {
	return oauthErr(http.StatusBadRequest, "invalid_grant", description)
}

func (s *Service) redeemCode(ctx context.Context, param TokenParam) (TokenResult, *OAuthError) {
	if param.Code == "" || param.CodeVerifier == "" {
		return TokenResult{}, oauthErr(http.StatusBadRequest, "invalid_request", "code and code_verifier are required")
	}
	codeHash := hashToken(param.Code)
	grant, found, err := s.repository.McpOAuth.FindGrantByCodeHash(ctx, codeHash)
	if err != nil {
		return TokenResult{}, serverErr(err)
	}
	now := s.now()
	if !found || !now.Before(grant.RequestExpiresAt) {
		return TokenResult{}, invalidGrant("code is unknown, used or expired")
	}
	if param.ClientID != grant.ClientID.String() {
		return TokenResult{}, invalidGrant("code was issued to another client")
	}
	if param.RedirectURI != "" && param.RedirectURI != grant.RedirectURI {
		return TokenResult{}, invalidGrant("redirect_uri does not match the authorization request")
	}
	if param.Resource != "" && grant.Resource != "" && param.Resource != grant.Resource {
		return TokenResult{}, oauthErr(http.StatusBadRequest, "invalid_target", "resource does not match the authorization request")
	}
	if !pkceMatches(param.CodeVerifier, grant.CodeChallenge) {
		return TokenResult{}, invalidGrant("code_verifier does not match")
	}
	result, tokens, oerr := s.issue(now)
	if oerr != nil {
		return TokenResult{}, oerr
	}
	ok, err := s.repository.McpOAuth.RedeemCode(ctx, grant.ID, codeHash, tokens, now)
	if err != nil {
		return TokenResult{}, serverErr(err)
	}
	if !ok {
		return TokenResult{}, invalidGrant("code was already used")
	}
	return result, nil
}

func (s *Service) refresh(ctx context.Context, param TokenParam) (TokenResult, *OAuthError) {
	if param.RefreshToken == "" {
		return TokenResult{}, oauthErr(http.StatusBadRequest, "invalid_request", "refresh_token is required")
	}
	refreshHash := hashToken(param.RefreshToken)
	grant, found, err := s.repository.McpOAuth.FindGrantByRefreshHash(ctx, refreshHash)
	if err != nil {
		return TokenResult{}, serverErr(err)
	}
	now := s.now()
	if !found || grant.RefreshExpiresAt == nil || !now.Before(*grant.RefreshExpiresAt) {
		return TokenResult{}, invalidGrant("refresh token is unknown, rotated or expired; connect again")
	}
	if param.ClientID != "" && param.ClientID != grant.ClientID.String() {
		return TokenResult{}, invalidGrant("refresh token was issued to another client")
	}
	result, tokens, oerr := s.issue(now)
	if oerr != nil {
		return TokenResult{}, oerr
	}
	ok, err := s.repository.McpOAuth.RotateTokens(ctx, grant.ID, refreshHash, tokens, now)
	if err != nil {
		return TokenResult{}, serverErr(err)
	}
	if !ok {
		return TokenResult{}, invalidGrant("refresh token was already used")
	}
	return result, nil
}

func (s *Service) issue(now time.Time) (TokenResult, mcpoauthrepo.Tokens, *OAuthError) {
	access, err := newToken("zkma_")
	if err != nil {
		return TokenResult{}, mcpoauthrepo.Tokens{}, serverErr(err)
	}
	refresh, err := newToken("zkmr_")
	if err != nil {
		return TokenResult{}, mcpoauthrepo.Tokens{}, serverErr(err)
	}
	tokens := mcpoauthrepo.Tokens{
		AccessHash:       hashToken(access),
		AccessExpiresAt:  now.Add(accessTTL),
		RefreshHash:      hashToken(refresh),
		RefreshExpiresAt: now.Add(refreshTTL),
	}
	return TokenResult{
		AccessToken:  access,
		TokenType:    "Bearer",
		ExpiresIn:    int(accessTTL.Seconds()),
		RefreshToken: refresh,
	}, tokens, nil
}
