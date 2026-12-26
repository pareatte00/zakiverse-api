package permission

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) GrantAllToSuperAdmin(ctx context.Context) error {
	stmt := RolePermission.INSERT(
		RolePermission.RoleSlug,
		RolePermission.PermissionKey,
		RolePermission.BypassOwnerScope,
	).QUERY(
		postgres.SELECT(
			postgres.String("super_admin"),
			Permission.Key,
			postgres.Bool(true),
		).FROM(Permission),
	).ON_CONFLICT(RolePermission.RoleSlug, RolePermission.PermissionKey).DO_NOTHING()

	if _, err := stmt.ExecContext(ctx, r.db); err != nil {
		return trace.Wrap(err)
	}
	return nil
}

func (r *Repository) CountSuperAdminAccounts(ctx context.Context) (int, error) {
	stmt := postgres.SELECT(postgres.COUNT(Account.ID)).
		FROM(Account.INNER_JOIN(Role, Role.Slug.EQ(Account.Role))).
		WHERE(Role.IsSuper.IS_TRUE())

	var dest struct{ Count int64 }
	if err := stmt.QueryContext(ctx, r.db, &dest); err != nil {
		return 0, trace.Wrap(err)
	}
	return int(dest.Count), nil
}
