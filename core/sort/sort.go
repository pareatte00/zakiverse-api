// Package sort builds a safe ORDER BY clause from user-supplied sort keys.
//
// Two concepts:
//
//   - Param  — bound from user input ("sort by which field, in which direction").
//     Modelled on pagination.Param: opaque value with getters/setters.
//   - Spec   — owned by the repository; registers the allowed sort keys and a
//     default fallback. Sort keys never reach SQL as raw strings —
//     unknown keys fall back to the registered default.
//
// Usage in a repo:
//
//	order := sort.NewSpec(Song.CreatedAt.DESC()).
//	    Allow(Song.Title.Name(),     Song.Title).
//	    Allow(Song.Artist.Name(),    Song.Artist).
//	    Allow(Song.CreatedAt.Name(), Song.CreatedAt).
//	    Apply(param.Sort)
package sort

import "github.com/go-jet/jet/v2/postgres"

// Direction is the typed sort direction. Construct from a request string via
// Direction(s); the Spec treats anything other than Desc as ASC.
type Direction string

const (
	Asc  Direction = "asc"
	Desc Direction = "desc"
)

// Param carries the user-supplied sort selection. Mirrors pagination.Param:
// opaque struct, immutable getters, chainable setters that return a new copy.
type Param struct {
	by        string
	direction Direction
}

// New returns an empty Param. Callers chain SetBy / SetDirection to fill it.
func New() Param {
	return Param{}
}

// By returns the requested sort key (empty when unset).
func (p Param) By() string { return p.by }

// SetBy sets the sort key. Returns a new Param.
func (p Param) SetBy(s string) Param {
	p.by = s
	return p
}

// Direction returns the requested direction (empty when unset, which Spec
// treats as ASC).
func (p Param) Direction() Direction { return p.direction }

// SetDirection sets the sort direction. Returns a new Param.
func (p Param) SetDirection(d Direction) Param {
	p.direction = d
	return p
}

// Spec collects the allowlist + default for one query's sort handling.
// Build via NewSpec().Allow(...).Allow(...) and finish with Apply.
type Spec struct {
	allowed  map[string]postgres.Expression
	fallback postgres.OrderByClause
}

// NewSpec creates a Spec with the given default ORDER BY clause used when the
// caller's sort key is empty or not in the allowlist.
func NewSpec(fallback postgres.OrderByClause) *Spec {
	return &Spec{
		allowed:  make(map[string]postgres.Expression),
		fallback: fallback,
	}
}

// Allow registers a public sort key and the column it maps to.
func (s *Spec) Allow(key string, col postgres.Expression) *Spec {
	s.allowed[key] = col
	return s
}

// Apply resolves the param into an ORDER BY clause. Unknown sort keys fall
// back to the spec's default; anything other than Desc is treated as ASC.
func (s *Spec) Apply(p Param) postgres.OrderByClause {
	col, ok := s.allowed[p.By()]
	if !ok {
		return s.fallback
	}
	// Postgres puts nulls first on DESC, so a nullable column sorted newest-first
	// would lead with the rows that have no value at all.
	if p.Direction() == Desc {
		return col.DESC().NULLS_LAST()
	}
	return col.ASC()
}
