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
