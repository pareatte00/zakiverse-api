package permission

import "context"

// Grant is the resolver's view of a single (role, permission) row.
type Grant struct {
	Granted          bool
	BypassOwnerScope bool
}

type Resolver interface {
	// IsSuper reports whether the role bypasses all permission checks.
	IsSuper(roleSlug string) bool

	// Grant reports whether the role has the permission, plus the grant's
	// bypass_owner_scope flag. For is_super roles, returns {true, true}.
	Grant(ctx context.Context, roleSlug string, key Key) (Grant, error)

	// EffectiveFor returns every grant the role holds.
	EffectiveFor(ctx context.Context, roleSlug string) (map[Key]Grant, error)

	Invalidate()
}
