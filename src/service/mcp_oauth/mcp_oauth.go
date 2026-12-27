// Package mcpoauth is the OAuth 2.1 authorization server behind the admin MCP
// server (/mcp). An AI client registers, sends the admin to the dashboard to
// approve, and gets tokens that act as that admin. Only token hashes are
// stored, so the database alone cannot act as any admin.
package mcpoauth

import (
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/repository"
)

const (
	requestTTL = 10 * time.Minute
	accessTTL  = time.Hour
	refreshTTL = 30 * 24 * time.Hour
	// Registrations no admin ever approved are dropped after this. AI clients keep
	// their client_id, so an approved one must stay known.
	unusedClientTTL = 30 * 24 * time.Hour
	touchEvery      = time.Minute
	// Life of the API token minted for one MCP request.
	callTokenMinutes = 5
)

// Exact callbacks AI clients may receive codes on. Loopback (any port) is the
// native-app redirect Claude Code and desktop clients use.
var allowedRedirects = []string{
	"https://claude.ai/api/mcp/auth_callback",
	"https://claude.com/api/mcp/auth_callback",
}

type Dependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Repository *repository.Repository
}

type Service struct {
	repository    *repository.Repository
	backOfficeURL string
	deployMode    string
	jwtSecret     string
	systemKey     string
	now           func() time.Time
}

func New(d Dependency) *Service {
	return &Service{
		repository:    d.Repository,
		backOfficeURL: strings.TrimRight(d.Config.Application.BackOfficeUrl, "/"),
		deployMode:    d.Config.Application.DeployMode,
		jwtSecret:     d.Credential.JwtSecret,
		systemKey:     d.Credential.SystemServiceKey,
		now:           time.Now,
	}
}

// Enabled reports whether this deployment serves the MCP server; it needs the
// dashboard URL to send admins to for approval.
func (s *Service) Enabled() bool { return s.backOfficeURL != "" }

// BackOfficeURL is the dashboard's origin, without a trailing slash.
func (s *Service) BackOfficeURL() string { return s.backOfficeURL }

// DeployMode is this deployment's DEPLOY_MODE (development, staging or production).
func (s *Service) DeployMode() string { return s.deployMode }

func redirectAllowed(raw string) bool {
	if slices.Contains(allowedRedirects, raw) {
		return true
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.User != nil || u.Fragment != "" {
		return false
	}
	host := u.Hostname()
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// redirectRegistered matches exactly, except that a loopback URI may use another
// port: a native app gets whatever port is free on each login (RFC 8252 §7.3).
func redirectRegistered(registered []string, raw string) bool {
	if slices.Contains(registered, raw) {
		return true
	}
	want, ok := loopbackWithoutPort(raw)
	return ok && slices.ContainsFunc(registered, func(uri string) bool {
		got, ok := loopbackWithoutPort(uri)
		return ok && got == want
	})
}

func loopbackWithoutPort(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || !redirectAllowed(raw) {
		return "", false
	}
	u.Host = u.Hostname()
	return u.String(), true
}
