package middleware

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func newMiddleware(logMode, deployMode string) *Middleware {
	var c config.ConfigConstant
	c.Application.LogMode = logMode
	c.Application.DeployMode = deployMode
	return &Middleware{config: c}
}

// The switch is off unless asked for, and LOG_MODE alone decides: staging runs
// DEPLOY_MODE=production and still needs to see payloads.
func TestLogPayloadGating(t *testing.T) {
	for _, tc := range []struct {
		logMode, deployMode string
		want                bool
	}{
		{cst.LogModeDevelopment, cst.DeployModeDevelopment, true},
		{cst.LogModeDevelopment, cst.DeployModeStaging, true},
		{cst.LogModeDevelopment, cst.DeployModeProduction, true},
		{cst.LogModeProduction, cst.DeployModeDevelopment, false},
		{cst.LogModeProduction, cst.DeployModeProduction, false},
		{"", cst.DeployModeDevelopment, false},
	} {
		if got := newMiddleware(tc.logMode, tc.deployMode).logPayload(); got != tc.want {
			t.Fatalf("log=%q deploy=%q: got %v want %v", tc.logMode, tc.deployMode, got, tc.want)
		}
	}
}

// The handler must still read the whole body. This is the failure that would
// break every POST route silently rather than loudly.
func TestPeekBodyRestoresFullStream(t *testing.T) {
	for _, size := range []int{0, 10, maxLoggedBodyBytes - 1, maxLoggedBodyBytes, maxLoggedBodyBytes * 3} {
		payload := bytes.Repeat([]byte("a"), size)
		req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(payload))

		peeked, truncated := peekBody(req)

		got, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatalf("size %d: handler read failed: %v", size, err)
		}
		if !bytes.Equal(got, payload) {
			t.Fatalf("size %d: handler saw %d bytes, want %d", size, len(got), size)
		}
		if wantTruncated := size > maxLoggedBodyBytes; truncated != wantTruncated {
			t.Fatalf("size %d: truncated=%v want %v", size, truncated, wantTruncated)
		}
		if len(peeked) > maxLoggedBodyBytes {
			t.Fatalf("size %d: peeked %d bytes, over the cap", size, len(peeked))
		}
	}
}

func TestPeekBodyHandlesNoBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if peeked, truncated := peekBody(req); peeked != nil || truncated {
		t.Fatalf("got %q / %v", peeked, truncated)
	}
}

// A file upload must not land in the access log.
func TestLoggableBodySkipsBinary(t *testing.T) {
	for _, tc := range []struct {
		contentType string
		want        bool
	}{
		{"application/json", true},
		{"application/json; charset=utf-8", true},
		{"application/merge-patch+json", true},
		{"text/csv", true},
		{"application/x-www-form-urlencoded", true},
		{"", true},
		{"multipart/form-data; boundary=x", false},
		{"application/zstd", false},
		{"application/octet-stream", false},
	} {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"a":1}`))
		req.Header.Set("Content-Type", tc.contentType)
		_, ok := loggableBody(req, []byte(`{"a":1}`), false)
		if ok != tc.want {
			t.Fatalf("content-type %q: got %v want %v", tc.contentType, ok, tc.want)
		}
	}
}

func TestLoggableBodyMarksTruncation(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Set("Content-Type", "application/json")
	body, ok := loggableBody(req, []byte("{"), true)
	text, isString := body.(string)
	if !ok || !isString || !strings.HasSuffix(text, "(truncated)") {
		t.Fatalf("got %#v ok=%v", body, ok)
	}
}

// A JSON body lands in the log line as a nested object, not an escaped string;
// a body that is not JSON stays a plain string.
func TestLoggableBodyNestsJSON(t *testing.T) {
	encode := func(body any) string {
		t.Helper()
		enc := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
		buf, err := enc.EncodeEntry(zapcore.Entry{Message: "request"}, []zap.Field{logger.Field(cst.LoggerKeyBody, body)})
		if err != nil {
			t.Fatalf("encode: %v", err)
		}
		return buf.String()
	}

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Set("Content-Type", "application/json")
	body, _ := loggableBody(req, []byte(`{"username":"nong","n":1}`), false)
	if line := encode(body); !strings.Contains(line, `"body":{"username":"nong","n":1}`) {
		t.Fatalf("JSON body not nested: %s", line)
	}

	req.Header.Set("Content-Type", "text/plain")
	body, _ = loggableBody(req, []byte(`hello`), false)
	if line := encode(body); !strings.Contains(line, `"body":"hello"`) {
		t.Fatalf("text body changed: %s", line)
	}
}

// Credentials never reach the log, whatever the deploy mode; everything else
// is logged as sent.
func TestHeaderFieldsMasksCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	for name, value := range map[string]string{
		"Authorization":   "Bearer eyJhbGciOi.secret.sig",
		"Cookie":          "session=abc123; theme=dark",
		"X-System-Key":    "system-secret",
		"X-Refresh-Token": "refresh-secret",
		"X-Locale":        "th",
		"Content-Type":    "application/json",
	} {
		c.Request.Header.Set(name, value)
	}

	got := headerFields(c)
	want := map[string]string{
		"Authorization":   "Bearer ***",
		"Cookie":          "***",
		"X-System-Key":    "***",
		"X-Refresh-Token": "***",
		"X-Locale":        "th",
		"Content-Type":    "application/json",
	}
	for name, value := range want {
		if got[name] != value {
			t.Fatalf("%s: got %q want %q", name, got[name], value)
		}
	}
}

// End to end through gin: the middleware runs, logs, and the handler still
// receives the body byte for byte. peekBody is tested in isolation above; this
// is the wiring, which is what would break every POST route.
func TestRequestLogLeavesBodyReadableByHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger.InitLogger(cst.DeployModeDevelopment)

	const payload = `{"username":"nong","secret":"hunter2"}`

	for _, logMode := range []string{cst.LogModeDevelopment, cst.LogModeProduction} {
		m := newMiddleware(logMode, cst.DeployModeDevelopment)

		var seen string
		engine := gin.New()
		engine.Use(m.RequestLog)
		engine.POST("/thing", func(c *gin.Context) {
			raw, err := io.ReadAll(c.Request.Body)
			if err != nil {
				t.Fatalf("log=%s: handler read failed: %v", logMode, err)
			}
			seen = string(raw)
			c.Status(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodPost, "/thing", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer token-value")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("log=%s: status %d", logMode, rec.Code)
		}
		if seen != payload {
			t.Fatalf("log=%s: handler saw %q, want %q", logMode, seen, payload)
		}
	}
}

func TestSecretBodiesAreNeverLogged(t *testing.T) {
	for path, want := range map[string]bool{
		"/v1/auth/discord": true,
		"/v1/auth/native":  true,
		"/mcp/oauth/token": true,
		"/v1/admin/pack":   false,
	} {
		if got := secretBody(path); got != want {
			t.Errorf("%s: secret=%v, want %v", path, got, want)
		}
	}
}
