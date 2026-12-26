package permission

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

type GrantLoader interface {
	FindAllGrants(ctx context.Context) ([]modelx.RolePermission, error)
	FindSuperRoles(ctx context.Context) ([]string, error)
}

type snapshot struct {
	byRole   map[string]map[Key]Grant
	super    map[string]bool
	loadedAt time.Time
}

type CachedResolver struct {
	loader  GrantLoader
	ttl     time.Duration
	current atomic.Pointer[snapshot]
	dirty   atomic.Bool
	refresh sync.Mutex
}

func NewCachedResolver(loader GrantLoader, ttl time.Duration) *CachedResolver {
	return &CachedResolver{loader: loader, ttl: ttl}
}

func (r *CachedResolver) Load(ctx context.Context) error {
	r.refresh.Lock()
	defer r.refresh.Unlock()

	grants, err := r.loader.FindAllGrants(ctx)
	if err != nil {
		return err
	}
	supers, err := r.loader.FindSuperRoles(ctx)
	if err != nil {
		return err
	}

	byRole := map[string]map[Key]Grant{}
	for _, g := range grants {
		k := Key(g.PermissionKey)
		if byRole[g.RoleSlug] == nil {
			byRole[g.RoleSlug] = map[Key]Grant{}
		}
		byRole[g.RoleSlug][k] = Grant{Granted: true, BypassOwnerScope: g.BypassOwnerScope}
	}

	super := map[string]bool{}
	for _, s := range supers {
		super[s] = true
	}

	r.current.Store(&snapshot{byRole: byRole, super: super, loadedAt: time.Now()})
	r.dirty.Store(false)
	return nil
}

func (r *CachedResolver) IsSuper(roleSlug string) bool {
	snap := r.current.Load()
	if snap == nil {
		return false
	}
	return snap.super[roleSlug]
}

func (r *CachedResolver) Grant(ctx context.Context, roleSlug string, key Key) (Grant, error) {
	snap, err := r.ensureFresh(ctx)
	if err != nil {
		return Grant{}, err
	}
	if snap.super[roleSlug] {
		return Grant{Granted: true, BypassOwnerScope: true}, nil
	}
	keys, ok := snap.byRole[roleSlug]
	if !ok {
		return Grant{}, nil
	}
	g, ok := keys[key]
	if !ok {
		return Grant{}, nil
	}
	return g, nil
}

func (r *CachedResolver) EffectiveFor(ctx context.Context, roleSlug string) (map[Key]Grant, error) {
	snap, err := r.ensureFresh(ctx)
	if err != nil {
		return nil, err
	}
	src := snap.byRole[roleSlug]
	out := make(map[Key]Grant, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out, nil
}

func (r *CachedResolver) Invalidate() { r.dirty.Store(true) }

func (r *CachedResolver) ensureFresh(ctx context.Context) (*snapshot, error) {
	snap := r.current.Load()
	stale := snap == nil || r.dirty.Load() || time.Since(snap.loadedAt) > r.ttl
	if !stale {
		return snap, nil
	}
	if err := r.Load(ctx); err != nil {
		if snap != nil {
			return snap, nil
		}
		return nil, err
	}
	return r.current.Load(), nil
}
