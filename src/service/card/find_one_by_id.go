package card

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	cardrepo "github.com/zakiverse/zakiverse-api/src/repository/card"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type Detail = cardrepo.Detail

func (s *Service) FindOneById(ctx context.Context, id uuid.UUID) (Detail, code.I) {
	result, found, err := s.repository.Card.FindOneDetailById(ctx, id)
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return Detail{}, code.ModelNotFound.Err()
	}
	return result, code.OK()
}
