package logger

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/zakiverse/zakiverse-api/core/cst"
	"go.uber.org/zap"
)

// Deployed modes log JSON so each entry is one line; staging keeps the stack
// trace as a field, production drops it.
func TestConfigForEncoding(t *testing.T) {
	for _, tc := range []struct {
		mode     string
		encoding string
		stack    bool
	}{
		{cst.DeployModeProduction, "json", false},
		{cst.DeployModeStaging, "json", true},
		{cst.DeployModeDevelopment, "console", true},
	} {
		config := configFor(tc.mode)
		if config.Encoding != tc.encoding {
			t.Fatalf("%s: encoding %q, want %q", tc.mode, config.Encoding, tc.encoding)
		}
		if hasStack := config.EncoderConfig.StacktraceKey != ""; hasStack != tc.stack {
			t.Fatalf("%s: stacktrace key %q", tc.mode, config.EncoderConfig.StacktraceKey)
		}
	}
}

// Info lines drop the caller field, warnings keep it.
func TestCallerOnlyOnWarnings(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stderr := os.Stderr
	os.Stderr = w
	t.Cleanup(func() {
		os.Stderr = stderr
		logger, infoLogger = zap.NewNop(), zap.NewNop()
	})

	InitLogger(cst.DeployModeStaging)
	Info("info line")
	Warning("warn line")
	// No Sync: on Windows it blocks on a pipe until the reader drains it.
	_ = w.Close()

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	callers := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("not JSON: %q", line)
		}
		_, has := entry["caller"]
		callers[entry["message"].(string)] = has
	}
	if callers["info line"] {
		t.Fatal("info line carries caller")
	}
	if !callers["warn line"] {
		t.Fatal("warn line lost caller")
	}
}
