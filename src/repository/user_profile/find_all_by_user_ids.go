package userprofile

import (
	"context"

	"github.com/go-jet/jet/v2/postgres"
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/src/repository/filter"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAllByUserIds maps players to their profile. Who never changed anything has none.
func (r *Repository) FindAllByUserIds(ctx context.Context, userIDs []uuid.UUID) (map[uuid.UUID]modelx.UserProfile, error) {
	profiles := make(map[uuid.UUID]modelx.UserProfile, len(userIDs))
	if len(userIDs) == 0 {
		return profiles, nil
	}

	var rows []modelx.UserProfile
	stmt := postgres.SELECT(UserProfile.AllColumns).
		FROM(UserProfile).
		WHERE(filter.InUUIDs(UserProfile.UserID, userIDs))
	if err := stmt.QueryContext(ctx, r.db, &rows); err != nil {
		return nil, trace.Wrap(err)
	}
	for _, row := range rows {
		profiles[row.UserID] = row
	}
	return profiles, nil
}
