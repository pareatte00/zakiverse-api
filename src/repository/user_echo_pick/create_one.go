package userechopick

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	UserID   uuid.UUID
	EchoID   uuid.UUID
	CardID   uuid.UUID
	PickedOn time.Time
	Spot     *int32
	IsNew    bool
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) error {
	stmt := UserEchoPick.INSERT(UserEchoPick.UserID, UserEchoPick.EchoID, UserEchoPick.CardID, UserEchoPick.PickedOn, UserEchoPick.Spot, UserEchoPick.IsNew).
		MODEL(model.UserEchoPick{
			UserID:   param.UserID,
			EchoID:   param.EchoID,
			CardID:   param.CardID,
			PickedOn: param.PickedOn,
			Spot:     param.Spot,
			IsNew:    param.IsNew,
		})

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
