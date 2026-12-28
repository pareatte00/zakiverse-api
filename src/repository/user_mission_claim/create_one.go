package usermissionclaim

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	UserID    uuid.UUID
	Mission   string
	ClaimedOn time.Time
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) error {
	stmt := UserMissionClaim.INSERT(UserMissionClaim.UserID, UserMissionClaim.Mission, UserMissionClaim.ClaimedOn).
		MODEL(model.UserMissionClaim{UserID: param.UserID, Mission: param.Mission, ClaimedOn: param.ClaimedOn})

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
