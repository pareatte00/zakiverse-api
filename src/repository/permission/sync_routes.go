package permission

import (
	"context"
	"time"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/zakiverse/zakiverse-api/core/permission"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) SyncRoutes(ctx context.Context, routes []permission.Route) (time.Time, error) {
	bootStart := time.Now()
	if len(routes) == 0 {
		return bootStart, nil
	}

	models := make([]model.Permission, len(routes))
	for i, route := range routes {
		var description *string
		if route.Description != "" {
			d := route.Description
			description = &d
		}
		models[i] = model.Permission{
			Key:                string(route.Key()),
			Method:             route.Method,
			Path:               route.Path,
			Description:        description,
			SupportsOwnerScope: route.SupportsOwnerScope,
			LastSeenAt:         bootStart,
		}
	}

	stmt := Permission.INSERT(
		Permission.Key,
		Permission.Method,
		Permission.Path,
		Permission.Description,
		Permission.SupportsOwnerScope,
		Permission.LastSeenAt,
	).MODELS(models).ON_CONFLICT(Permission.Key).DO_UPDATE(
		postgres.SET(
			Permission.Method.SET(Permission.EXCLUDED.Method),
			Permission.Path.SET(Permission.EXCLUDED.Path),
			Permission.Description.SET(Permission.EXCLUDED.Description),
			Permission.SupportsOwnerScope.SET(Permission.EXCLUDED.SupportsOwnerScope),
			Permission.LastSeenAt.SET(Permission.EXCLUDED.LastSeenAt),
		),
	)

	if _, err := stmt.ExecContext(ctx, r.db); err != nil {
		return time.Time{}, trace.Wrap(err)
	}
	return bootStart, nil
}

func (r *Repository) DeleteOrphanRoutes(ctx context.Context, bootStart time.Time) (int64, error) {
	stmt := Permission.DELETE().
		WHERE(Permission.LastSeenAt.LT(postgres.TimestampzT(bootStart)))

	res, err := stmt.ExecContext(ctx, r.db)
	if err != nil {
		return 0, trace.Wrap(err)
	}
	return res.RowsAffected()
}
