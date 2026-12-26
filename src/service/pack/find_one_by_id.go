package pack

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	packcardrepo "github.com/zakiverse/zakiverse-api/src/repository/pack_card"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CardDetail = packcardrepo.Detail

type FindOneByIdPayload struct {
	Pack  modelx.Pack
	Cards []CardDetail
}

func (s *Service) FindOneById(ctx context.Context, id uuid.UUID) (FindOneByIdPayload, code.I) {
	pack, found, err := s.repository.Pack.FindOneById(ctx, id)
	if err != nil {
		return FindOneByIdPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return FindOneByIdPayload{}, code.ModelNotFound.Err()
	}

	cards, err := s.repository.PackCard.FindAllByPack(ctx, id)
	if err != nil {
		return FindOneByIdPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return FindOneByIdPayload{Pack: pack, Cards: cards}, code.OK()
}
