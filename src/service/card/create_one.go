package card

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	animerepo "github.com/zakiverse/zakiverse-api/src/repository/anime"
	cardrepo "github.com/zakiverse/zakiverse-api/src/repository/card"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	imagelink "github.com/zakiverse/zakiverse-api/src/service/image_link"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

// AnimeParam names the anime by its MyAnimeList id and describes it in case it
// has to be created.
type AnimeParam struct {
	MalID      int32
	Title      string
	Synopsis   string
	CoverImage *string
}

type CreateOneParam struct {
	MalID    int32
	Rarity   model.CardRarity
	Name     string
	Image    string
	Config   modelx.CardConfig
	TagID    uuid.UUID
	Favorite int32
	// AnimeID picks an existing anime; when nil, Anime is found or created.
	AnimeID *uuid.UUID
	Anime   AnimeParam
}

func (s *Service) CreateOne(ctx context.Context, param CreateOneParam) (Detail, code.I) {
	if codeErr := s.checkNewImages(ctx, param); !codeErr.OK() {
		return Detail{}, codeErr
	}

	var created modelx.Card
	codeErr := s.repository.TxFuncCode(ctx, func(txRepo *repository.Repository) code.I {
		animeID, codeErr := resolveAnime(ctx, txRepo, param)
		if !codeErr.OK() {
			return codeErr
		}

		var err error
		created, err = txRepo.Card.CreateOne(ctx, cardrepo.CreateOneParam{
			MalID:    param.MalID,
			AnimeID:  animeID,
			Rarity:   param.Rarity,
			Name:     param.Name,
			Image:    param.Image,
			Config:   param.Config.String(),
			TagID:    param.TagID,
			Favorite: param.Favorite,
		})
		return writeError(err)
	})
	if !codeErr.OK() {
		return Detail{}, codeErr
	}
	return s.FindOneById(ctx, created.ID)
}

// checkNewImages opens the links before the transaction starts, so a slow host
// does not hold it.
func (s *Service) checkNewImages(ctx context.Context, param CreateOneParam) code.I {
	if codeErr := imagelink.Check(ctx, s.outbound.Image, "image", &param.Image, nil); !codeErr.OK() {
		return codeErr
	}
	if codeErr := imagelink.Check(ctx, s.outbound.Image, "config.background_image", param.Config.BackgroundImage, nil); !codeErr.OK() {
		return codeErr
	}
	if param.AnimeID != nil || param.Anime.CoverImage == nil {
		return code.OK()
	}
	// The cover is only saved when the anime is new.
	_, found, err := s.repository.Anime.FindOneByMalId(ctx, param.Anime.MalID)
	if err != nil {
		return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if found {
		return code.OK()
	}
	return imagelink.Check(ctx, s.outbound.Image, "anime_cover_image", param.Anime.CoverImage, nil)
}

func resolveAnime(ctx context.Context, txRepo *repository.Repository, param CreateOneParam) (uuid.UUID, code.I) {
	if param.AnimeID != nil {
		anime, found, err := txRepo.Anime.FindOneById(ctx, *param.AnimeID)
		if err != nil {
			return uuid.Nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
		}
		if !found {
			return uuid.Nil, code.ModelNotFound.Err().WithFields(validator.FieldError{Field: "anime_id", Rule: "exists"})
		}
		return anime.ID, code.OK()
	}

	anime, found, err := txRepo.Anime.FindOneByMalId(ctx, param.Anime.MalID)
	if err != nil {
		return uuid.Nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if found {
		return anime.ID, code.OK()
	}

	anime, err = txRepo.Anime.CreateOne(ctx, animerepo.CreateOneParam{
		MalID:      param.Anime.MalID,
		Title:      param.Anime.Title,
		Synopsis:   param.Anime.Synopsis,
		CoverImage: param.Anime.CoverImage,
	})
	if pgerror.IsUniqueViolation(err) {
		return uuid.Nil, code.AnimeAlreadyExists.Err().WithError(err)
	}
	if err != nil {
		return uuid.Nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return anime.ID, code.OK()
}

// writeError maps a failed card write: a card is unique per (mal_id, tag_id)
// and its tag must exist.
func writeError(err error) code.I {
	if err == nil {
		return code.OK()
	}
	if pgerror.IsUniqueViolation(err) {
		return code.CardAlreadyExists.Err().WithError(err)
	}
	if pgerror.IsFKViolation(err) {
		return code.DbConstraintForeignKey.Err().WithFields(validator.FieldError{
			Field: pgerror.ReferencedTable(err),
			Rule:  "referenced",
		}).WithError(err)
	}
	return code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
}
