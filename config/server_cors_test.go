package config

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Every header a handler or middleware reads from a request. A browser client
// cannot send one that preflight does not allow by name, so a header added to
// a handler has to be added to SetCors too.
var readRequestHeaders = []string{
	"Authorization", "Content-Type", "X-Locale", "X-System-Key",
}

func TestPreflightAllowsEveryHeaderTheAPIReads(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	SetCors(router, []string{"https://backoffice.example"})
	router.POST("/v1/pack/:id/pull", func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodOptions, "/v1/pack/x/pull", nil)
	req.Header.Set("Origin", "https://backoffice.example")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	req.Header.Set("Access-Control-Request-Headers", strings.ToLower(strings.Join(readRequestHeaders, ",")))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)

	if res.Code != http.StatusNoContent && res.Code != http.StatusOK {
		t.Fatalf("preflight refused: %d", res.Code)
	}
	allowed := strings.ToLower(res.Header().Get("Access-Control-Allow-Headers"))
	for _, header := range readRequestHeaders {
		if !strings.Contains(allowed, strings.ToLower(header)) {
			t.Errorf("preflight does not allow %s (allowed: %s)", header, allowed)
		}
	}

	// Exposed headers ride on the real response, not on the preflight.
	actual := httptest.NewRequest(http.MethodPost, "/v1/pack/x/pull", nil)
	actual.Header.Set("Origin", "https://backoffice.example")
	res = httptest.NewRecorder()
	router.ServeHTTP(res, actual)
	if !strings.Contains(strings.ToLower(res.Header().Get("Access-Control-Expose-Headers")), "x-trace-id") {
		t.Error("X-Trace-Id is not exposed to browser clients")
	}
}
