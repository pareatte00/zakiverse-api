package migrationfile

import (
	"slices"
	"testing"
)

func TestStatements(t *testing.T) {
	plain := "CREATE TABLE a (id int);\nCREATE TABLE b (id int);\n"
	if got := Statements(plain); !slices.Equal(got, []string{plain}) {
		t.Fatalf("plain file split: %q", got)
	}
	none := "-- atlas:txmode none\n\n-- a comment; with a semicolon\nSET lock_timeout = 0;\nDROP INDEX CONCURRENTLY IF EXISTS x;\nCREATE INDEX CONCURRENTLY x ON t (c);\n"
	want := []string{"SET lock_timeout = 0", "DROP INDEX CONCURRENTLY IF EXISTS x", "CREATE INDEX CONCURRENTLY x ON t (c)"}
	if got := Statements(none); !slices.Equal(got, want) {
		t.Fatalf("txmode none: %q, want %q", got, want)
	}
}
