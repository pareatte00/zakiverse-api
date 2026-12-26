package logger

import (
	"log"

	"github.com/zakiverse/zakiverse-api/core/cst"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Defaults to a no-op rather than nil so a log call before InitLogger discards
// the line instead of panicking on a nil dereference. That path is real: tests
// exercise packages that log without building a logger, and in production a
// failure early in startup would otherwise crash on the very line trying to
// report it. InitLogger replaces this wholesale.
var logger = zap.NewNop()

// infoLogger serves Debug and Info without the caller field: on the access log,
// the most frequent line, it always named the same middleware line. Warnings
// and errors keep it, since there it says which handler failed.
var infoLogger = zap.NewNop()

// configFor picks the encoder: JSON on every deployed mode, so a log collector
// gets one entry per line — the console encoder prints a stack trace over many
// lines and each became its own entry. Text stays for local development only.
func configFor(deployMode string) zap.Config {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.MessageKey = "message"

	var config zap.Config
	switch deployMode {
	case cst.DeployModeProduction:
		config = zap.NewProductionConfig()
		encoderConfig.StacktraceKey = ""
	case cst.DeployModeStaging:
		// Stack traces kept, as one escaped field inside the JSON line.
		config = zap.NewProductionConfig()
	default:
		config = zap.NewDevelopmentConfig()
	}
	config.EncoderConfig = encoderConfig
	return config
}

func InitLogger(deployMode string) {
	config := configFor(deployMode)

	var err error
	// AddStacktrace at ErrorLevel — zap.NewDevelopmentConfig() defaults to
	// WarnLevel which attaches a stack to every 4xx response log. Stacks are
	// only useful for unexpected failures (5xx); 4xx is expected client error.
	logger, err = config.Build(zap.AddCallerSkip(1), zap.AddStacktrace(zapcore.ErrorLevel))
	if err != nil {
		log.Fatalf("[Error]->Failed to initialize logger : %s", err)
	}
	config.DisableCaller = true
	infoLogger, err = config.Build(zap.AddStacktrace(zapcore.ErrorLevel))
	if err != nil {
		log.Fatalf("[Error]->Failed to initialize logger : %s", err)
	}

	infoLogger.Info("Initialized logger successfully")
}

func Debug(msg string, fields ...zap.Field) {
	infoLogger.Debug(msg, fields...)
}

func Info(msg string, fields ...zap.Field) {
	infoLogger.Info(msg, fields...)
}

func Warning(msg string, fields ...zap.Field) {
	logger.Warn(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	logger.Error(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	logger.Fatal(msg, fields...)
}

func Panic(msg string, fields ...zap.Field) {
	logger.Panic(msg, fields...)
}

// ErrorSkip and WarningSkip attribute the caller field `skip` frames above
// their own caller, for helpers that log on behalf of whoever called them — so
// the field names that caller rather than the helper's own, always-identical
// line. skip of 0 is what the plain functions above already do.
//
// Kept as wrappers rather than something returning a *zap.Logger: the base
// logger carries AddCallerSkip(1) to hop the wrapper frame, so a logger handed
// out for direct use would silently sit one frame too high.
func ErrorSkip(skip int, msg string, fields ...zap.Field) {
	logger.WithOptions(zap.AddCallerSkip(skip)).Error(msg, fields...)
}

func WarningSkip(skip int, msg string, fields ...zap.Field) {
	logger.WithOptions(zap.AddCallerSkip(skip)).Warn(msg, fields...)
}

// ErrorNoStack logs at error level WITHOUT zap's automatic stacktrace, for a
// caller carrying a more accurate one of its own. A recovered panic is the
// case: zap would capture the recovery site, having already lost the frames
// that crashed.
func ErrorNoStack(msg string, fields ...zap.Field) {
	logger.WithOptions(zap.AddStacktrace(zapcore.FatalLevel)).Error(msg, fields...)
}

func Field(key string, value any) zap.Field {
	return zap.Any(key, value)
}
