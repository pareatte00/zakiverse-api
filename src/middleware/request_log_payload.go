package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/cst"
)

// maxLoggedBodyBytes caps what one line can carry. A large
// upload does not belong in an access log, and an unbounded cap would turn one upload into a log-forwarding incident even
// locally.
const maxLoggedBodyBytes = 4 << 10

// logPayload reports whether this request's headers and body should be logged.
// LOG_MODE alone decides, so a deploy running DEPLOY_MODE=production (staging
// does) can still turn it on; credential headers are masked in headerFields.
func (m *Middleware) logPayload() bool {
	return m.config.Application.LogMode == cst.LogModeDevelopment
}

// restoredBody hands the handler back a stream that starts with the bytes the
// logger already consumed and continues with the untouched remainder.
type restoredBody struct {
	io.Reader
	io.Closer
}

// peekBody reads up to the cap and restores the request body.
//
// The remainder is NOT buffered: the returned body is a MultiReader over what
// was read plus the original stream, so a 10 MB upload still streams to the
// handler while only the first few KB are held for the log.
func peekBody(r *http.Request) (peeked []byte, truncated bool) {
	if r.Body == nil || r.Body == http.NoBody {
		return nil, false
	}

	// One byte past the cap, purely to detect that more was there.
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxLoggedBodyBytes+1))
	if err != nil {
		// Restore what was read anyway; the handler will hit the same error.
		r.Body = restoredBody{Reader: io.MultiReader(bytes.NewReader(raw), r.Body), Closer: r.Body}
		return nil, false
	}

	r.Body = restoredBody{Reader: io.MultiReader(bytes.NewReader(raw), r.Body), Closer: r.Body}

	if len(raw) > maxLoggedBodyBytes {
		return raw[:maxLoggedBodyBytes], true
	}
	return raw, false
}

// secretBody reports whether a request body carries credentials and must never
// be logged, even with LOG_MODE=development.
func secretBody(path string) bool {
	return path == "/v1/auth/discord" || path == "/v1/auth/native" || path == "/mcp/oauth/token"
}

// loggableBody renders the body for one log field, or returns false when it is
// not worth logging: a binary or multipart payload is noise at best and can be
// megabytes of escaped bytes at worst, so only its type is reported.
//
// A complete JSON body comes back as json.RawMessage so the log line nests it
// as an object instead of one escaped string; anything else stays a string.
func loggableBody(r *http.Request, peeked []byte, truncated bool) (any, bool) {
	if len(peeked) == 0 {
		return nil, false
	}
	if !isTextualContentType(r.Header.Get("Content-Type")) {
		return nil, false
	}
	if truncated {
		return string(peeked) + "…(truncated)", true
	}
	if json.Valid(peeked) {
		return json.RawMessage(peeked), true
	}
	return string(peeked), true
}

// isTextualContentType keeps the log to payloads a human can read. An empty
// content type is treated as textual: a bodied request without one is almost
// always a hand-rolled curl, which is exactly what this switch exists for.
func isTextualContentType(header string) bool {
	if strings.TrimSpace(header) == "" {
		return true
	}
	mediaType, _, err := mime.ParseMediaType(header)
	if err != nil {
		return false
	}
	switch {
	case mediaType == "application/json",
		mediaType == "application/x-www-form-urlencoded",
		mediaType == "application/xml",
		strings.HasPrefix(mediaType, "text/"):
		return true
	case strings.HasSuffix(mediaType, "+json"):
		return true
	default:
		// multipart/form-data, application/zstd, application/octet-stream …
		return false
	}
}

// maskedHeaders are always logged as "***", keeping only an auth scheme word
// ("Bearer ***"), because payload logging can be on in a deployed environment.
var maskedHeaders = map[string]struct{}{
	"authorization":       {},
	"proxy-authorization": {},
	"cookie":              {},
	"set-cookie":          {},
	"x-system-key":        {},
}

// Header names carrying any of these are masked too, so a new credential
// header does not leak before someone remembers to list it.
var maskedHeaderParts = []string{"token", "secret", "password", "api-key", "apikey"}

// headerFields flattens the request headers for one log field, credentials
// masked.
func headerFields(c *gin.Context) map[string]string {
	out := make(map[string]string, len(c.Request.Header))
	for name, values := range c.Request.Header {
		value := strings.Join(values, ", ")
		if isMaskedHeader(name) {
			value = maskHeaderValue(name, value)
		}
		out[name] = value
	}
	return out
}

func isMaskedHeader(name string) bool {
	lower := strings.ToLower(name)
	if _, ok := maskedHeaders[lower]; ok {
		return true
	}
	for _, part := range maskedHeaderParts {
		if strings.Contains(lower, part) {
			return true
		}
	}
	return false
}

// maskHeaderValue keeps the scheme word only on Authorization headers; on any
// other header the first word can be the secret itself ("session=abc;").
func maskHeaderValue(name, value string) string {
	lower := strings.ToLower(name)
	if lower != "authorization" && lower != "proxy-authorization" {
		return "***"
	}
	if scheme, _, found := strings.Cut(value, " "); found && scheme != "" {
		return scheme + " ***"
	}
	return "***"
}
