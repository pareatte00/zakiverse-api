package userpullhistory

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateManyParam struct {
	UserID     uuid.UUID
	PackID     uuid.UUID
	CardID     uuid.UUID
	Rarity     model.CardRarity
	IsPity     bool
	IsFeatured bool
	IsNew      bool
}

func (r *Repository) CreateMany(ctx context.Context, params []CreateManyParam) error {
	if len(params) == 0 {
		return nil
	}

	models := make([]model.UserPullHistory, len(params))
	for i, p := range params {
		models[i] = model.UserPullHistory{
			UserID:     p.UserID,
			PackID:     p.PackID,
			CardID:     p.CardID,
			Rarity:     p.Rarity,
			IsPity:     p.IsPity,
			IsFeatured: p.IsFeatured,
			IsNew:      p.IsNew,
		}
	}

	stmt := UserPullHistory.INSERT(
		UserPullHistory.UserID,
		UserPullHistory.PackID,
		UserPullHistory.CardID,
		UserPullHistory.Rarity,
		UserPullHistory.IsPity,
		UserPullHistory.IsFeatured,
		UserPullHistory.IsNew,
	).MODELS(models)

	_, err := stmt.ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
