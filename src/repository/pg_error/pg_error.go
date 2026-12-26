package pgerror

import (
	"errors"

	"github.com/lib/pq"
)

const pgForeignKeyViolation = "23503"
const pgRestrictViolation = "23001"
const pgUniqueViolation = "23505"
const pgCheckViolation = "23514"

// IsFKViolation reports whether a reference blocked the write. Postgres raises
// TWO codes for that: 23503 for NO ACTION (and inserts pointing at a missing
// parent), 23001 for ON DELETE/UPDATE RESTRICT. Matching only 23503 makes every
// RESTRICT-protected delete fall through to a 500.
func IsFKViolation(err error) bool {
	return hasCode(err, pgForeignKeyViolation) || hasCode(err, pgRestrictViolation)
}

func IsUniqueViolation(err error) bool {
	return hasCode(err, pgUniqueViolation)
}

// IsCheckViolation reports whether a CHECK constraint blocked the write. Use it
// where the rule is cross-field and the caller sent a partial patch, so no
// request-level validator could have caught it.
func IsCheckViolation(err error) bool {
	return hasCode(err, pgCheckViolation)
}

// ReferencedTable returns the table that blocked the write, or "" when the error
// is not a foreign-key/restrict violation.
//
// Postgres reports the REFERENCING table here — deleting a song that still has
// charts yields "chart", not "song". That is what makes a useful message
// possible: a parent can be referenced from several tables (a song is blocked by
// either chart or ad), so the constraint alone is what says which one.
func ReferencedTable(err error) string {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return ""
	}
	if string(pqErr.Code) != pgForeignKeyViolation && string(pqErr.Code) != pgRestrictViolation {
		return ""
	}
	return pqErr.Table
}

// ConstraintName returns the violated constraint, or "" when the error carries
// none. Useful as debug detail when the table alone is ambiguous.
func ConstraintName(err error) string {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return ""
	}
	return pqErr.Constraint
}

func hasCode(err error, code string) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) && string(pqErr.Code) == code {
		return true
	}
	return false
}
