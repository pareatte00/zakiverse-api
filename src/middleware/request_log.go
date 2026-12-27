package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
	"go.uber.org/zap"
)

// slowRead is where a successful GET earns the full access line back.
const slowRead = time.Second

// routineRead is a fast successful GET: the bulk of traffic, so its line is cut
// to what traces it (route, status, trace_id, account_id) rather than dropped.
func routineRead(method string, status int, latency time.Duration) bool {
	return method == http.MethodGet && status >= 200 && status < 300 && latency < slowRead
}

// RequestLog emits one structured access-log line per request to stdout
// (method, path, status, trace_id, account_id; plus latency, client IP, locale
// and role on every line except a routine read — see routineRead). Under
// LOG_MODE=development every line is full and also carries the request's
// headers and body — see request_log_payload.go. Registered first in the global chain so latency
// covers the whole handler stack. Health-probe traffic is skipped to keep the
// access log (and downstream log-forwarding volume) clean.
func (m *Middleware) RequestLog(c *gin.Context) {
	start := time.Now()

	// Read before the handler runs: it consumes the body. peekBody puts the
	// stream back, so nothing downstream notices.
	verbose := m.logPayload()
	var peeked []byte
	var truncated bool
	if verbose && !secretBody(c.Request.URL.Path) {
		peeked, truncated = peekBody(c.Request)
	}

	c.Next()

	// CORS preflight — pure browser handshake, no signal.
	if c.Request.Method == http.MethodOptions {
		return
	}

	// Route template (e.g. /v1/pack/:id/pull), not the raw URL, so
	// per-endpoint aggregation isn't shattered by path UUIDs. Empty for NoRoute.
	path := c.FullPath()
	if path == "" {
		path = c.Request.URL.Path
	}
	if path == "/health" || path == "/health/ready" {
		return
	}

	latency := time.Since(start)
	fields := []zap.Field{
		logger.Field(cst.LoggerKeyMethod, c.Request.Method),
		logger.Field(cst.LoggerKeyPath, path),
		logger.Field(cst.LoggerKeyStatus, c.Writer.Status()),
		logger.Field(cst.LoggerKeyTraceId, c.GetString(cst.MiddlewareKeyTraceId)),
	}

	// Set only on authenticated routes (AuthFirebase); omit the keys otherwise.
	accountId := c.GetString(cst.MiddlewareKeyAccountId)
	if accountId != "" {
		fields = append(fields, logger.Field(cst.LoggerKeyAccountId, accountId))
	}

	if routineRead(c.Request.Method, c.Writer.Status(), latency) && !verbose {
		logger.Info("request", fields...)
		return
	}

	// No user_agent: the longest field on the most frequent line.
	fields = append(fields,
		logger.Field(cst.LoggerKeyLatencyMs, latency.Milliseconds()),
		logger.Field(cst.LoggerKeyClientIp, c.ClientIP()),
		logger.Field(cst.LoggerKeyLocale, c.GetString(cst.MiddlewareKeyLocale)),
	)
	if accountId != "" {
		fields = append(fields, logger.Field(cst.LoggerKeyRole, c.GetString(cst.MiddlewareKeyAccountRole)))
	}

	// LOG_MODE=development only. Credential headers are masked; bodies are
	// logged as sent (JSON nested as an object).
	if verbose {
		fields = append(fields, logger.Field(cst.LoggerKeyHeaders, headerFields(c)))
		if body, ok := loggableBody(c.Request, peeked, truncated); ok {
			fields = append(fields, logger.Field(cst.LoggerKeyBody, body))
		}
	}

	logger.Info("request", fields...)
}
