package permission

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) FindAllGrants(ctx context.Context) ([]modelx.RolePermission, error) {
	stmt := postgres.SELECT(RolePermission.AllColumns).
		FROM(RolePermission).
		ORDER_BY(RolePermission.RoleSlug.ASC(), RolePermission.PermissionKey.ASC())

	var out []modelx.RolePermission
	if err := stmt.QueryContext(ctx, r.db, &out); err != nil {
		return nil, trace.Wrap(err)
	}
	return out, nil
}

func (r *Repository) FindSuperRoles(ctx context.Context) ([]string, error) {
	stmt := postgres.SELECT(Role.Slug.AS("slug")).
		FROM(Role).
		WHERE(Role.IsSuper.IS_TRUE())

	var rows []struct{ Slug string }
	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = row.Slug
	}
	return out, nil
}
