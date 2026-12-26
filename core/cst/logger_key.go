package cst

const (
	LoggerKeyError   = "error"
	LoggerKeyCode    = "code"
	LoggerKeyMessage = "message"
	LoggerKeyDebug   = "debug"
	// origin is the file:line our code was at when the failure happened, which
	// debug's flattened function chain cannot say. Distinct from zap's caller,
	// which names where the line was LOGGED.
	LoggerKeyOrigin  = "origin"
	LoggerKeyTraceId = "trace_id"

	LoggerKeyBaseUrl = "base_url"

	LoggerKeyValidator = "validator_error"

	LoggerKeyErrorContext = "error_context"

	LoggerKeyMethod    = "method"
	LoggerKeyPath      = "path"
	LoggerKeyStatus    = "status"
	LoggerKeyLatencyMs = "latency_ms"
	LoggerKeyUserAgent = "user_agent"
	LoggerKeyClientIp  = "client_ip"
	LoggerKeyAccountId = "account_id"
	LoggerKeyRole      = "role"
	LoggerKeyLocale    = "locale"

	// Set only under LOG_MODE=development — see Middleware.logPayload.
	LoggerKeyHeaders = "headers"
	LoggerKeyBody    = "body"

	// Recovered panic. panic_stack is captured with debug.Stack() at the recover
	// point, which still holds the crashing frames; zap's own stacktrace would
	// only show the recovery middleware.
	LoggerKeyPanic      = "panic"
	LoggerKeyPanicStack = "panic_stack"

	// Readiness probe. Logged on a CHANGE only — see monitoring.logHealthChange.
	LoggerKeyReady    = "ready"
	LoggerKeyDatabase = "database"
)
