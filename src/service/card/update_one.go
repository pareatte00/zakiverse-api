package card

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	imagelink "github.com/zakiverse/zakiverse-api/src/service/image_link"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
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

	if opt.IsDefined(param.Image) || opt.IsDefined(param.Config) {
		current, found, err := s.repository.Card.FindOneById(ctx, id)
		if err != nil {
			return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !found {
			return Detail{}, code.ModelNotFound.Err()
		}
		if opt.IsDefined(param.Image) {
			if codeErr := imagelink.Check(ctx, s.outbound.Image, "image", &param.Image.V, &current.Image); !codeErr.OK() {
				return Detail{}, codeErr
			}
		}
		if codeErr := imagelink.Check(ctx, s.outbound.Image, "config.background_image", param.Config.V.BackgroundImage, current.CardConfig().BackgroundImage); !codeErr.OK() {
			return Detail{}, codeErr
		}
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
