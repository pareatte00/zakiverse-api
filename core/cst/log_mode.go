package cst

// LogMode controls how much of a request the access log carries.
//
// Deliberately separate from DeployMode: DeployMode also picks the logger's
// encoder, sampling and stacktrace behaviour, so reusing it would mean
// changing all of that just to look at a payload. This is one switch with one
// job, and it is off unless explicitly set.
type LogMode = string

const (
	// LogModeProduction logs the access line only — method, path, status,
	// latency and the existing client/auth context. The default when LOG_MODE
	// is unset.
	LogModeProduction LogMode = "production"

	// LogModeDevelopment additionally logs the request's headers, credentials
	// masked, and its body as sent. Bodies can hold player data, so leave it
	// off on the production app.
	LogModeDevelopment LogMode = "development"
)
