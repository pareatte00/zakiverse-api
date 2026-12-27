package account

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (s *Service) FindOneByFirebaseUID(ctx context.Context, firebaseUID string) (modelx.Account, code.I) {
	result, found, err := s.repository.Account.FindOneByFirebaseUID(ctx, firebaseUID)
	if err != nil {
		return modelx.Account{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.Account{}, code.ModelNotFound.Err()
	}
	return result, code.OK()
}
