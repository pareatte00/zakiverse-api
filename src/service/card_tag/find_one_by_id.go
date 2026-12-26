package cardtag

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (s *Service) FindOneById(ctx context.Context, id uuid.UUID) (modelx.CardTag, code.I) {
	result, found, err := s.repository.CardTag.FindOneById(ctx, id)
	if err != nil {
		return modelx.CardTag{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.CardTag{}, code.ModelNotFound.Err()
	}
	return result, code.OK()
}
