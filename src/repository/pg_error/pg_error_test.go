package pgerror

import (
	"errors"
	"testing"

	"github.com/lib/pq"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func TestIsFKViolationCoversBothCodes(t *testing.T) {
	cases := []struct {
		name string
		code string
		want bool
	}{
		// ON DELETE RESTRICT raises 23001, not 23503. Matching only 23503 turns
		// every RESTRICT-protected delete into a 500 instead of a 409.
		{"restrict_violation", "23001", true},
		{"foreign_key_violation", "23503", true},
		{"unique_violation", "23505", false},
		{"unrelated", "42601", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := &pq.Error{Code: pq.ErrorCode(tc.code)}
			if got := IsFKViolation(err); got != tc.want {
				t.Fatalf("IsFKViolation(%s) = %v, want %v", tc.code, got, tc.want)
			}
		})
	}
}

// Repositories return errors through trace.Wrap, so the check has to survive
// unwrapping or it never fires in practice.
func TestIsFKViolationThroughWrappedError(t *testing.T) {
	wrapped := trace.Wrap(&pq.Error{Code: pq.ErrorCode("23001")})
	if !IsFKViolation(wrapped) {
		t.Fatal("IsFKViolation() = false for a wrapped restrict violation, want true")
	}
}

// The blocking table is what turns a generic "something references this" into a
// message the UI can act on, so it has to survive both codes and trace.Wrap.
func TestReferencedTable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"restrict violation", &pq.Error{Code: "23001", Table: "chart"}, "chart"},
		{"fk violation", &pq.Error{Code: "23503", Table: "ad"}, "ad"},
		{"wrapped", trace.Wrap(&pq.Error{Code: "23001", Table: "chart"}), "chart"},
		{"unique violation is not a reference block", &pq.Error{Code: "23505", Table: "chart"}, ""},
		{"not a pg error", errors.New("boom"), ""},
		{"nil", nil, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ReferencedTable(tc.err); got != tc.want {
				t.Fatalf("ReferencedTable() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestConstraintName(t *testing.T) {
	if got := ConstraintName(trace.Wrap(&pq.Error{Code: "23001", Constraint: "chart_song_id_fkey"})); got != "chart_song_id_fkey" {
		t.Fatalf("ConstraintName() = %q, want %q", got, "chart_song_id_fkey")
	}
	if got := ConstraintName(errors.New("boom")); got != "" {
		t.Fatalf("ConstraintName(non-pg) = %q, want empty", got)
	}
}

func TestIsUniqueViolation(t *testing.T) {
	if !IsUniqueViolation(trace.Wrap(&pq.Error{Code: pq.ErrorCode("23505")})) {
		t.Fatal("IsUniqueViolation() = false for 23505, want true")
	}
	if IsUniqueViolation(&pq.Error{Code: pq.ErrorCode("23001")}) {
		t.Fatal("IsUniqueViolation() = true for 23001, want false")
	}
}
