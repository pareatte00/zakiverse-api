// Package migrationfile splits a migration file into what to execute, for code
// that applies migrations without atlas (live tests, benchmarks).
package migrationfile

import "strings"

const txModeNone = "-- atlas:txmode none"

// Statements returns the file as one Exec, or statement by statement when it
// is marked "-- atlas:txmode none": Postgres runs a multi-statement Exec in an
// implicit transaction, where CREATE INDEX CONCURRENTLY is refused. Those files
// hold plain statements only, so splitting on ";" is safe.
func Statements(body string) []string {
	if !strings.Contains(body, txModeNone) {
		return []string{body}
	}
	var code strings.Builder
	for line := range strings.Lines(body) {
		if !strings.HasPrefix(strings.TrimSpace(line), "--") {
			code.WriteString(line)
		}
	}
	var out []string
	for stmt := range strings.SplitSeq(code.String(), ";") {
		if stmt = strings.TrimSpace(stmt); stmt != "" {
			out = append(out, stmt)
		}
	}
	return out
}
