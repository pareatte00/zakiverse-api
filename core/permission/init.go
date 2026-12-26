package permission

import (
	"context"
	"time"

	cst "github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
)

// BootStore is everything Init needs from the permission repository: the
// boot-time catalog/grant maintenance methods plus the GrantLoader the resolver
// reads from. *repository/permission.Repository satisfies it.
type BootStore interface {
	GrantLoader
	SyncRoutes(ctx context.Context, routes []Route) (time.Time, error)
	DeleteOrphanRoutes(ctx context.Context, bootStart time.Time) (int64, error)
	GrantAllToSuperAdmin(ctx context.Context) error
	CountSuperAdminAccounts(ctx context.Context) (int, error)
}

// Init runs the permission boot sequence and returns a loaded resolver: sync
// the codegen routes into the permission table, prune orphan rows, force
// super_admin to hold every permission, then load the resolver. Idempotent on
// every boot; fatals on any failure. A missing super_admin only warns: accounts
// are created by the first Discord login, so a fresh database has none yet.
func Init(ctx context.Context, store BootStore, ttl time.Duration) *CachedResolver {
	bootStart, err := store.SyncRoutes(ctx, KnownAllRoutes())
	if err != nil {
		logger.Fatal("permission: SyncRoutes failed", logger.Field(cst.LoggerKeyError, err))
	}
	if n, err := store.DeleteOrphanRoutes(ctx, bootStart); err != nil {
		logger.Fatal("permission: DeleteOrphanRoutes failed", logger.Field(cst.LoggerKeyError, err))
	} else if n > 0 {
		logger.Info("permission: pruned orphan routes", logger.Field("count", n))
	}
	if err := store.GrantAllToSuperAdmin(ctx); err != nil {
		logger.Fatal("permission: GrantAllToSuperAdmin failed", logger.Field(cst.LoggerKeyError, err))
	}
	resolver := NewCachedResolver(store, ttl)
	if err := resolver.Load(ctx); err != nil {
		logger.Fatal("permission: resolver.Load failed", logger.Field(cst.LoggerKeyError, err))
	}
	if n, err := store.CountSuperAdminAccounts(ctx); err != nil {
		logger.Fatal("permission: lockout self-test query failed", logger.Field(cst.LoggerKeyError, err))
	} else if n < 1 {
		logger.Warning("permission: no super_admin account exists; nobody can reach the admin routes until one is promoted via psql")
	}
	return resolver
}
