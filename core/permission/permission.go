// Package permission is the route-based permission vocabulary, emitted by
// cmd/codegen/permission from a walk of src/router/*.go. The DB owns grants;
// this package owns which keys exist.
package permission

type Key string

func (k Key) String() string { return string(k) }

type Scope string

const (
	ScopeAll  Scope = "all"
	ScopeSelf Scope = "self"
)

// Route is one (method, path) the codegen discovered in a router file.
type Route struct {
	Method             string
	Path               string
	SupportsOwnerScope bool
	Description        string
}

// Key returns the canonical permission key for this route, "METHOD:path".
func (r Route) Key() Key { return Key(r.Method + ":" + r.Path) }
