// Package filter provides nil-aware composable WHERE-clause helpers for
// jet/postgres queries. Each helper returns a BoolExpression when the input
// is "set" (non-nil pointer, non-empty slice, etc.) and nil otherwise.
//
// Combine results with And, which skips nil entries:
//
//	where := filter.And(
//	    filter.EqString(Song.Genre, param.Genre),
//	    filter.IsEmptyString(Song.Genre, param.GenreIsEmpty),
//	    filter.ILike(param.Search, Song.TitleEn, Song.Artist),
//	)
package filter

import (
	"strings"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
)

// ===== Equality =====

// EqString emits col = *v, or nil if v is nil.
func EqString(col postgres.StringExpression, v *string) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.EQ(postgres.String(*v))
}

// EqUUID emits col = *v, or nil if v is nil.
func EqUUID(col postgres.StringExpression, v *uuid.UUID) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.EQ(postgres.UUID(*v))
}

// EqInt emits col = *v, or nil if v is nil.
func EqInt(col postgres.IntegerExpression, v *int32) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.EQ(postgres.Int32(*v))
}

// EqFloat emits col = *v, or nil if v is nil.
func EqFloat(col postgres.FloatExpression, v *float64) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.EQ(postgres.Float(*v))
}

// EqBool emits col = *v, or nil if v is nil.
func EqBool(col postgres.BoolExpression, v *bool) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.EQ(postgres.Bool(*v))
}

// ===== Inequality =====

// NotEqString emits col != *v, or nil if v is nil.
func NotEqString(col postgres.StringExpression, v *string) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.NOT_EQ(postgres.String(*v))
}

// NotEqUUID emits col != *v, or nil if v is nil.
func NotEqUUID(col postgres.StringExpression, v *uuid.UUID) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.NOT_EQ(postgres.UUID(*v))
}

// NotEqInt emits col != *v, or nil if v is nil.
func NotEqInt(col postgres.IntegerExpression, v *int32) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.NOT_EQ(postgres.Int32(*v))
}

// NotEqFloat emits col != *v, or nil if v is nil.
func NotEqFloat(col postgres.FloatExpression, v *float64) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.NOT_EQ(postgres.Float(*v))
}

// NotEqBool emits col != *v, or nil if v is nil.
func NotEqBool(col postgres.BoolExpression, v *bool) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.NOT_EQ(postgres.Bool(*v))
}

// ===== Null =====

// IsNull returns:
//   - col IS NULL     when *v == true
//   - col IS NOT NULL when *v == false
//   - nil             when v is nil
func IsNull(col postgres.Expression, v *bool) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	if *v {
		return col.IS_NULL()
	}
	return col.IS_NOT_NULL()
}

// IsEmptyString returns:
//   - col = ”  when *v == true
//   - col <> ” when *v == false
//   - nil       when v is nil
//
// Use for NOT NULL text columns where "" is the canonical "absent" (the
// non-nullable counterpart of IsNull).
func IsEmptyString(col postgres.StringExpression, v *bool) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	if *v {
		return col.EQ(postgres.String(""))
	}
	return col.NOT_EQ(postgres.String(""))
}

// ===== Set membership =====

// InUUIDs emits col IN (vs...) for non-empty slice, nil otherwise.
func InUUIDs(col postgres.StringExpression, vs []uuid.UUID) postgres.BoolExpression {
	if len(vs) == 0 {
		return nil
	}
	exprs := make([]postgres.Expression, len(vs))
	for i, v := range vs {
		exprs[i] = postgres.UUID(v)
	}
	return col.IN(exprs...)
}

// InStrings emits col IN (vs...) for non-empty slice, nil otherwise.
func InStrings(col postgres.StringExpression, vs []string) postgres.BoolExpression {
	if len(vs) == 0 {
		return nil
	}
	exprs := make([]postgres.Expression, len(vs))
	for i, v := range vs {
		exprs[i] = postgres.String(v)
	}
	return col.IN(exprs...)
}

// NotInUUIDs emits col NOT IN (vs...) for non-empty slice, nil otherwise.
// Note: SQL NOT IN excludes NULL-valued rows (NULL != x is unknown). Combine
// with IsNull if you want to include them.
func NotInUUIDs(col postgres.StringExpression, vs []uuid.UUID) postgres.BoolExpression {
	if len(vs) == 0 {
		return nil
	}
	exprs := make([]postgres.Expression, len(vs))
	for i, v := range vs {
		exprs[i] = postgres.UUID(v)
	}
	return col.NOT_IN(exprs...)
}

// NotInStrings emits col NOT IN (vs...) for non-empty slice, nil otherwise.
// See NotInUUIDs for the NULL caveat.
func NotInStrings(col postgres.StringExpression, vs []string) postgres.BoolExpression {
	if len(vs) == 0 {
		return nil
	}
	exprs := make([]postgres.Expression, len(vs))
	for i, v := range vs {
		exprs[i] = postgres.String(v)
	}
	return col.NOT_IN(exprs...)
}

// ===== Inclusive ranges =====

// RangeInt emits col >= *gte AND col <= *lte. Each bound is optional.
// Returns nil when both bounds are nil.
func RangeInt(col postgres.IntegerExpression, gte, lte *int32) postgres.BoolExpression {
	var out postgres.BoolExpression
	if gte != nil {
		out = col.GT_EQ(postgres.Int32(*gte))
	}
	if lte != nil {
		cond := col.LT_EQ(postgres.Int32(*lte))
		if out == nil {
			out = cond
		} else {
			out = out.AND(cond)
		}
	}
	return out
}

// RangeFloat emits col >= *gte AND col <= *lte. Each bound is optional.
// Returns nil when both bounds are nil.
func RangeFloat(col postgres.FloatExpression, gte, lte *float64) postgres.BoolExpression {
	var out postgres.BoolExpression
	if gte != nil {
		out = col.GT_EQ(postgres.Float(*gte))
	}
	if lte != nil {
		cond := col.LT_EQ(postgres.Float(*lte))
		if out == nil {
			out = cond
		} else {
			out = out.AND(cond)
		}
	}
	return out
}

// RangeTime emits col >= *gte AND col <= *lte. Each bound is optional.
// Returns nil when both bounds are nil.
func RangeTime(col postgres.TimestampzExpression, gte, lte *time.Time) postgres.BoolExpression {
	var out postgres.BoolExpression
	if gte != nil {
		out = col.GT_EQ(postgres.TimestampzT(*gte))
	}
	if lte != nil {
		cond := col.LT_EQ(postgres.TimestampzT(*lte))
		if out == nil {
			out = cond
		} else {
			out = out.AND(cond)
		}
	}
	return out
}

// ===== Exclusive bounds =====

// GtInt emits col > *v, or nil if v is nil.
func GtInt(col postgres.IntegerExpression, v *int32) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.GT(postgres.Int32(*v))
}

// LtInt emits col < *v, or nil if v is nil.
func LtInt(col postgres.IntegerExpression, v *int32) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.LT(postgres.Int32(*v))
}

// GtFloat emits col > *v, or nil if v is nil.
func GtFloat(col postgres.FloatExpression, v *float64) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.GT(postgres.Float(*v))
}

// LtFloat emits col < *v, or nil if v is nil.
func LtFloat(col postgres.FloatExpression, v *float64) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.LT(postgres.Float(*v))
}

// GtTime emits col > *v, or nil if v is nil.
func GtTime(col postgres.TimestampzExpression, v *time.Time) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.GT(postgres.TimestampzT(*v))
}

// LtTime emits col < *v, or nil if v is nil.
func LtTime(col postgres.TimestampzExpression, v *time.Time) postgres.BoolExpression {
	if v == nil {
		return nil
	}
	return col.LT(postgres.TimestampzT(*v))
}

// ===== Pattern matching =====

// ILike emits a case-insensitive substring match across one or more columns,
// combined with OR. Returns nil when v is nil or no columns are passed.
//
// LIKE wildcards (% _ \) inside the user-supplied value are escaped so they
// match literally — typing "50%" searches for the substring "50%", not
// "50<anything>".
//
// Implemented as LOWER(col) LIKE LOWER(pattern) because jet's core dialect
// doesn't expose postgres ILIKE directly. Equivalent for ASCII; non-ASCII
// case folding follows whatever LOWER() does in your database collation.
func ILike(v *string, cols ...postgres.StringExpression) postgres.BoolExpression {
	if v == nil || len(cols) == 0 {
		return nil
	}
	pattern := postgres.LOWER(postgres.String("%" + escapeLikePattern(*v) + "%"))
	var out postgres.BoolExpression
	for _, c := range cols {
		cond := postgres.LOWER(c).LIKE(pattern)
		if out == nil {
			out = cond
		} else {
			out = out.OR(cond)
		}
	}
	return out
}

// escapeLikePattern escapes the LIKE wildcards (% _ \) so user input matches
// literally. Order matters: escape the backslash first, otherwise the
// backslashes we add when escaping % and _ get double-escaped.
func escapeLikePattern(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)
	s = strings.ReplaceAll(s, `_`, `\_`)
	return s
}

// ===== Combinators =====

// Or combines all non-nil expressions with OR. Returns nil when every input is
// nil, so an Or group can be fed straight into And without turning the whole
// clause into a no-op.
func Or(exprs ...postgres.BoolExpression) postgres.BoolExpression {
	var out postgres.BoolExpression
	for _, e := range exprs {
		if e == nil {
			continue
		}
		if out == nil {
			out = e
			continue
		}
		out = out.OR(e)
	}
	return out
}

// And combines all non-nil expressions with AND. Returns TRUE if every input
// is nil, so it is safe to feed directly into WHERE.
func And(exprs ...postgres.BoolExpression) postgres.BoolExpression {
	var out postgres.BoolExpression
	for _, e := range exprs {
		if e == nil {
			continue
		}
		if out == nil {
			out = e
			continue
		}
		out = out.AND(e)
	}
	if out == nil {
		return postgres.Bool(true)
	}
	return out
}
