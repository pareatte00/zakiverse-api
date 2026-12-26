package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/core/global"
	"github.com/zakiverse/zakiverse-api/core/locale"
	"github.com/zakiverse/zakiverse-api/logger"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
	"go.uber.org/zap"
)

type HttpResponse struct {
	Timestamp string `json:"timestamp"`
	Payload   any    `json:"payload,omitempty"`
	Meta      any    `json:"meta,omitempty"`
	Debug     any    `json:"debug,omitempty"`
	Version   string `json:"version"`
}

type ErrorResponse struct {
	Timestamp string      `json:"timestamp"`
	TraceId   string      `json:"trace_id"`
	Error     ErrorDetail `json:"error"`
	Debug     any         `json:"debug,omitempty"`
	Version   string      `json:"version"`
}

type ErrorDetail struct {
	Code    code.Code `json:"code"`
	Message string    `json:"message"`
	Fields  any       `json:"fields,omitempty"`
	// Context names the record the failure is about — NOT rejected input. A
	// client should keep rendering Message and use this only to say which
	// record; treating it like Fields would report an identifier as if the
	// caller had typed it.
	Context map[string]string `json:"context,omitempty"`
}

type HttpParam struct {
	payload any
	meta    any
	debug   error
}

type ErrorParam struct {
	fields  any
	context map[string]string
	debug   error
	silent  bool
	// message, when set, replaces the code's own text in the body — for the
	// one case where an admin authored the sentence the player should read.
	message string
}

func NewHttp() *HttpParam {
	return &HttpParam{}
}

func (p *HttpParam) WithPayload(payload any) *HttpParam {
	p.payload = payload
	return p
}

func (p *HttpParam) WithDebug(debug error) *HttpParam {
	p.debug = debug
	return p
}

func (p *HttpParam) WithMeta(meta any) *HttpParam {
	p.meta = meta
	return p
}

func NewError() *ErrorParam {
	return &ErrorParam{}
}

func (p *ErrorParam) WithDebug(debug error) *ErrorParam {
	p.debug = debug
	return p
}

// WithFields attaches structured field-level errors. Empty / nil slices are
// silently ignored so the typed-nil case (codeErr.Fields() when nothing was
// set) doesn't render as `"fields": null`.
func (p *ErrorParam) WithFields(fields []validator.FieldError) *ErrorParam {
	if len(fields) > 0 {
		p.fields = fields
	}
	return p
}

// WithContext attaches the identity of the record the failure is about. Empty
// maps are ignored so `"context": {}` never reaches the client.
func (p *ErrorParam) WithContext(ctx map[string]string) *ErrorParam {
	if len(ctx) > 0 {
		p.context = ctx
	}
	return p
}

// WithMessage overrides the code's localized message with text of the
// caller's own. Empty is ignored so the code's message stays the default.
func (p *ErrorParam) WithMessage(message string) *ErrorParam {
	if message != "" {
		p.message = message
	}
	return p
}

func (p *ErrorParam) Silent() *ErrorParam {
	p.silent = true
	return p
}

func Http(c *gin.Context, statusCode int, param *HttpParam) {
	var payload any
	if param != nil && param.payload != nil {
		payload = param.payload
	}

	var debug any
	if global.IsDevMode() && param != nil && param.debug != nil {
		debug = param.debug.Error()
	}

	var meta any
	if param != nil && param.meta != nil {
		meta = param.meta
	}

	c.JSON(statusCode, HttpResponse{
		Timestamp: time.Now().Format(time.RFC3339),
		Payload:   payload,
		Meta:      meta,
		Debug:     debug,
		Version:   global.AppVersion(),
	})
}

// RequestPath is the route template (/v1/chart/:id/score-session), not the raw
// URL, so per-endpoint aggregation is not shattered by path UUIDs. The template
// is empty on a NoRoute, where the raw path is the only thing there is.
func RequestPath(c *gin.Context) string {
	if p := c.FullPath(); p != "" {
		return p
	}
	if c.Request != nil && c.Request.URL != nil {
		return c.Request.URL.Path
	}
	return ""
}

// FromCode answers with everything the failure carries: its fields, the record
// it is about, and the underlying error.
//
// Exists because the three-part spelling was easy to under-fill. A service would
// compute "currency_code is not accepted, you sent banana", the handler would
// write `NewError().WithDebug(...)`, and the field data was silently dropped —
// 405 call sites, each one an independent chance to forget. There is nothing to
// forget here.
//
// Reach for Error directly only when the response must differ from what the
// failure says: a bare code.Code with no code.I, or a deliberate omission.
func FromCode(c *gin.Context, codeErr code.I) {
	Error(c, codeErr.Code(), NewError().
		WithFields(codeErr.Fields()).
		WithContext(codeErr.Context()).
		WithDebug(codeErr.Error()))
}

func Error(c *gin.Context, co code.Code, param *ErrorParam) {
	loc := locale.GetLocale(c)
	cod, statusCode := code.GetStatusCode(co)
	msg := code.GetMessage(co, loc)
	if param != nil && param.message != "" {
		msg = param.message
	}

	var debug any
	if global.IsDevMode() && param != nil && param.debug != nil {
		debug = param.debug.Error()
	}

	// Log the underlying cause in ALL environments (server-side log only). The
	// response body keeps `debug` dev-only above, so internals aren't leaked to
	// clients — but without this a 5xx in prod logs only code + trace_id.
	var debugErr error
	if param != nil && param.debug != nil {
		debugErr = param.debug
	}

	var fds any
	if param != nil && param.fields != nil {
		fds = param.fields
	}

	var ctx map[string]string
	if param != nil {
		ctx = param.context
	}

	if param == nil || !param.silent {
		fields := []zap.Field{logger.Field(cst.LoggerKeyCode, co)}
		// Repeated from the access log line so this one stands alone — without
		// them the only way to learn which endpoint threw is a trace_id join.
		if c.Request != nil {
			fields = append(fields,
				logger.Field(cst.LoggerKeyMethod, c.Request.Method),
				logger.Field(cst.LoggerKeyPath, RequestPath(c)),
			)
		}
		if traceId := context.GetTraceId(c); traceId != "" {
			fields = append(fields, logger.Field(cst.LoggerKeyTraceId, traceId))
		}
		if debugErr != nil {
			fields = append(fields, logger.Field(cst.LoggerKeyDebug, debugErr.Error()))
			if origin := trace.Origin(debugErr); origin != "" {
				fields = append(fields, logger.Field(cst.LoggerKeyOrigin, origin))
			}
		}
		if fds != nil {
			fields = append(fields, logger.Field(cst.LoggerKeyValidator, fds))
		}
		if len(ctx) > 0 {
			fields = append(fields, logger.Field(cst.LoggerKeyErrorContext, ctx))
		}

		logMsg := code.GetMessage(co, locale.EN)
		// Skip one frame so caller names the handler that responded. Without it
		// every error in the app reports the same line in this file.
		if statusCode >= http.StatusInternalServerError {
			logger.ErrorSkip(1, logMsg, fields...)
		} else {
			logger.WarningSkip(1, logMsg, fields...)
		}
	}

	c.JSON(statusCode, ErrorResponse{
		Timestamp: time.Now().Format(time.RFC3339),
		TraceId:   context.GetTraceId(c),
		Error: ErrorDetail{
			Code:    cod,
			Message: msg,
			Fields:  fds,
			Context: ctx,
		},
		Debug:   debug,
		Version: global.AppVersion(),
	})
}
