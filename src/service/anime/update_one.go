package anime

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	imagelink "github.com/zakiverse/zakiverse-api/src/service/image_link"
	opt "github.com/zakiverse/zakiverse-api/util/optional"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type UpdateOneParam struct {
	Title      opt.Optional[string]
	Synopsis   opt.Optional[string]
	CoverImage opt.Optional[*string]
}

func (s *Service) UpdateOne(ctx context.Context, id uuid.UUID, param UpdateOneParam) (modelx.Anime, code.I) {
	patch := modelx.AnimePatch{
		Title:      param.Title,
		Synopsis:   param.Synopsis,
		CoverImage: param.CoverImage,
	}

	if opt.IsDefinedAndNotNil(param.CoverImage) {
		current, found, err := s.repository.Anime.FindOneById(ctx, id)
		if err != nil {
			return modelx.Anime{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !found {
			return modelx.Anime{}, code.ModelNotFound.Err()
		}
		if codeErr := imagelink.Check(ctx, s.outbound.Image, "cover_image", param.CoverImage.V, current.CoverImage); !codeErr.OK() {
			return modelx.Anime{}, codeErr
		}
	}

	updated, found, err := s.repository.Anime.UpdateOne(ctx, id, patch)
	if err != nil {
		return modelx.Anime{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.Anime{}, code.ModelNotFound.Err()
	}
	return updated, code.OK()
}
