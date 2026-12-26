package card

import (
	"context"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CreateOneParam struct {
	MalID    int32
	AnimeID  uuid.UUID
	Rarity   model.CardRarity
	Name     string
	Image    string
	Config   string
	TagID    uuid.UUID
	Favorite int32
}

func (r *Repository) CreateOne(ctx context.Context, param CreateOneParam) (row modelx.Card, err error) {
	stmt := Card.INSERT(
		Card.MalID,
		Card.AnimeID,
		Card.Rarity,
		Card.Name,
		Card.Image,
		Card.Config,
		Card.TagID,
		Card.Favorite,
	).MODEL(model.Card{
		MalID:    param.MalID,
		AnimeID:  param.AnimeID,
		Rarity:   param.Rarity,
		Name:     param.Name,
		Image:    param.Image,
		Config:   param.Config,
		TagID:    param.TagID,
		Favorite: param.Favorite,
	}).RETURNING(Card.AllColumns)

	if err := stmt.QueryContext(ctx, r.db, &row); err != nil {
		return row, trace.Wrap(err)
	}
	return row, nil
}
