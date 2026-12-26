package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
)

func TestRoutineRead(t *testing.T) {
	for _, tc := range []struct {
		method  string
		status  int
		latency time.Duration
		want    bool
	}{
		{http.MethodGet, http.StatusOK, 20 * time.Millisecond, true},
		{http.MethodGet, http.StatusNoContent, 0, true},
		{http.MethodGet, http.StatusOK, slowRead, false},
		{http.MethodGet, http.StatusNotModified, 0, false},
		{http.MethodGet, http.StatusNotFound, 0, false},
		{http.MethodGet, http.StatusInternalServerError, 0, false},
		{http.MethodPost, http.StatusOK, 0, false},
		{http.MethodPut, http.StatusOK, 0, false},
		{http.MethodDelete, http.StatusOK, 0, false},
	} {
		if got := routineRead(tc.method, tc.status, tc.latency); got != tc.want {
			t.Fatalf("%s %d %s: got %v want %v", tc.method, tc.status, tc.latency, got, tc.want)
		}
	}
}

// A routine read keeps only what traces it; anything else keeps the full line.
func TestRequestLogSlimsRoutineReads(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr := os.Stderr
	os.Stderr = w
	logger.InitLogger(cst.DeployModeStaging)
	os.Stderr = stderr
	t.Cleanup(func() { logger.InitLogger(cst.DeployModeDevelopment) })

	m := newMiddleware(cst.LogModeProduction, cst.DeployModeStaging)
	engine := gin.New()
	engine.Use(m.RequestLog)
	engine.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })
	engine.GET("/missing", func(c *gin.Context) { c.Status(http.StatusNotFound) })
	engine.POST("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodGet, "/ok", nil),
		httptest.NewRequest(http.MethodGet, "/missing", nil),
		httptest.NewRequest(http.MethodPost, "/ok", nil),
	} {
		engine.ServeHTTP(httptest.NewRecorder(), req)
	}
	// No Sync: on Windows it blocks on a pipe until the reader drains it.
	_ = w.Close()

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	full := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil || entry["message"] != "request" {
			continue
		}
		for _, key := range []string{cst.LoggerKeyMethod, cst.LoggerKeyPath, cst.LoggerKeyStatus, cst.LoggerKeyTraceId} {
			if _, ok := entry[key]; !ok {
				t.Fatalf("line lost %s: %s", key, line)
			}
		}
		if _, ok := entry[cst.LoggerKeyUserAgent]; ok {
			t.Fatalf("user_agent logged: %s", line)
		}
		_, hasLatency := entry[cst.LoggerKeyLatencyMs]
		full[entry[cst.LoggerKeyMethod].(string)+" "+entry[cst.LoggerKeyPath].(string)] = hasLatency
	}

	want := map[string]bool{"GET /ok": false, "GET /missing": true, "POST /ok": true}
	for route, isFull := range want {
		got, ok := full[route]
		if !ok {
			t.Fatalf("%s: no access line in %s", route, out)
		}
		if got != isFull {
			t.Fatalf("%s: full line %v, want %v", route, got, isFull)
		}
	}
}
