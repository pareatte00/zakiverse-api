package card

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
)

type UpdateOneParam struct {
	Rarity   opt.Optional[model.CardRarity]
	Name     opt.Optional[string]
	Image    opt.Optional[string]
	Config   opt.Optional[modelx.CardConfig]
	TagID    opt.Optional[uuid.UUID]
	Favorite opt.Optional[int32]
}

func (s *Service) UpdateOne(ctx context.Context, id uuid.UUID, param UpdateOneParam) (Detail, code.I) {
	patch := modelx.CardPatch{
		Rarity:   param.Rarity,
		Name:     param.Name,
		Image:    param.Image,
		TagID:    param.TagID,
		Favorite: param.Favorite,
	}
	if opt.IsDefined(param.Config) {
		patch.Config = opt.Defined(param.Config.V.String())
	}

	_, found, err := s.repository.Card.UpdateOne(ctx, id, patch)
	if err != nil {
		return Detail{}, writeError(err)
	}
	if !found {
		return Detail{}, code.ModelNotFound.Err()
	}
	return s.FindOneById(ctx, id)
}
