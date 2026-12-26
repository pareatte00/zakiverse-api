package anime

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	animerepo "github.com/zakiverse/zakiverse-api/src/repository/anime"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	imagelink "github.com/zakiverse/zakiverse-api/src/service/image_link"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type CreateOneParam struct {
	MalID      int32
	Title      string
	Synopsis   string
	CoverImage *string
}

func (s *Service) CreateOne(ctx context.Context, param CreateOneParam) (modelx.Anime, code.I) {
	if codeErr := imagelink.Check(ctx, s.outbound.Image, "cover_image", param.CoverImage, nil); !codeErr.OK() {
		return modelx.Anime{}, codeErr
	}

	created, err := s.repository.Anime.CreateOne(ctx, animerepo.CreateOneParam{
		MalID:      param.MalID,
		Title:      param.Title,
		Synopsis:   param.Synopsis,
		CoverImage: param.CoverImage,
	})
	if pgerror.IsUniqueViolation(err) {
		return modelx.Anime{}, code.AnimeAlreadyExists.Err().WithFields(validator.FieldError{
			Field:         Anime.MalID.Name(),
			RejectedValue: param.MalID,
		})
	}
	if err != nil {
		return modelx.Anime{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return created, code.OK()
}
