package userbalance

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindOneByUserId returns the user's balance; a user who never earned or spent
// has no row yet and reads as 0.
func (s *Service) FindOneByUserId(ctx context.Context, userID uuid.UUID) (modelx.UserBalance, code.I) {
	result, found, err := s.repository.UserBalance.FindOneByUserId(ctx, userID)
	if err != nil {
		return modelx.UserBalance{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.UserBalance{UserID: userID}, code.OK()
	}
	return result, code.OK()
}
