package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/service"
	mcpoauthservice "github.com/zakiverse/zakiverse-api/src/service/mcp_oauth"
)

func TestMcpServerNeedsBackOfficeURL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	serve := func(engine *gin.Engine, method, path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		return rec
	}

	off := gin.New()
	McpServer(off, &service.Service{McpOAuth: mcpoauthservice.New(mcpoauthservice.Dependency{})})
	if rec := serve(off, http.MethodPost, "/mcp"); rec.Code != http.StatusNotFound {
		t.Fatalf("without BACKOFFICE_URL /mcp must not exist, got %d", rec.Code)
	}

	conf := config.ConfigConstant{}
	conf.Application.BackOfficeUrl = "https://bo.example"
	on := gin.New()
	McpServer(on, &service.Service{McpOAuth: mcpoauthservice.New(mcpoauthservice.Dependency{Config: conf})})

	if rec := serve(on, http.MethodGet, "/.well-known/oauth-authorization-server"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/mcp/oauth/token") {
		t.Fatalf("auth server metadata: %d %s", rec.Code, rec.Body)
	}
	if rec := serve(on, http.MethodGet, "/.well-known/oauth-protected-resource/mcp"); rec.Code != http.StatusOK {
		t.Fatalf("resource metadata: %d", rec.Code)
	}
	rec := serve(on, http.MethodPost, "/mcp")
	if rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Header().Get("WWW-Authenticate"), "resource_metadata=") {
		t.Fatalf("/mcp without a token: %d %q", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}
}
