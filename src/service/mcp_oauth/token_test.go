package mcpoauth

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"
)

func TestPKCE(t *testing.T) {
	verifier := strings.Repeat("v", 50)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if !pkceMatches(verifier, challenge) {
		t.Fatal("matching verifier rejected")
	}
	if pkceMatches(strings.Repeat("w", 50), challenge) {
		t.Fatal("wrong verifier accepted")
	}
	if pkceMatches("short", challenge) {
		t.Fatal("too-short verifier accepted")
	}
}

func TestRedirectAllowlist(t *testing.T) {
	for uri, want := range map[string]bool{
		"https://claude.ai/api/mcp/auth_callback":    true,
		"https://claude.com/api/mcp/auth_callback":   true,
		"http://localhost:53682/callback":            true,
		"http://127.0.0.1:9000/cb":                   true,
		"http://[::1]:9000/cb":                       true,
		"https://claude.ai/api/mcp/other":            false,
		"https://evil.example/api/mcp/auth_callback": false,
		"http://localhost.evil.example/callback":     false,
		"https://localhost/callback":                 false,
		"http://user@localhost/callback":             false,
		"javascript:alert(1)":                        false,
	} {
		if got := redirectAllowed(uri); got != want {
			t.Errorf("%s: allowed=%v, want %v", uri, got, want)
		}
	}
}

func TestLoopbackRedirectMayChangePort(t *testing.T) {
	registered := []string{"http://localhost:41001/callback", "https://claude.ai/api/mcp/auth_callback"}
	for uri, want := range map[string]bool{
		"http://localhost:41001/callback":              true,
		"http://localhost:41002/callback":              true,
		"http://localhost/callback":                    true,
		"https://claude.ai/api/mcp/auth_callback":      true,
		"http://localhost:41002/other":                 false,
		"http://localhost:41002/callback?x=1":          false,
		"http://127.0.0.1:41001/callback":              false,
		"http://user@localhost:41002/callback":         false,
		"https://claude.ai:8443/api/mcp/auth_callback": false,
	} {
		if got := redirectRegistered(registered, uri); got != want {
			t.Errorf("%s: registered=%v, want %v", uri, got, want)
		}
	}
}

func TestCleanClientName(t *testing.T) {
	if got := cleanClientName("ab" + strings.Repeat("ก", 120)); got != "ab"+strings.Repeat("ก", 98) {
		t.Errorf("long Thai name: %q", got)
	}
	if got := cleanClientName(" Cla\x00ude\xff "); got != "Claude" {
		t.Errorf("unstorable characters: %q", got)
	}
}
