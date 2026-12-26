package usercard

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	usercardrepo "github.com/zakiverse/zakiverse-api/src/repository/user_card"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type CreateOneParam struct {
	UserID uuid.UUID
	CardID uuid.UUID
}

func (s *Service) CreateOne(ctx context.Context, param CreateOneParam) (modelx.UserCard, code.I) {
	created, err := s.repository.UserCard.CreateOne(ctx, usercardrepo.CreateOneParam{
		UserID: param.UserID,
		CardID: param.CardID,
	})
	if pgerror.IsUniqueViolation(err) {
		return modelx.UserCard{}, code.AccountCardAlreadyOwned.Err()
	}
	if pgerror.IsFKViolation(err) {
		return modelx.UserCard{}, code.DbConstraintForeignKey.Err().WithFields(validator.FieldError{
			Field: pgerror.ReferencedTable(err),
			Rule:  "referenced",
		}).WithError(err)
	}
	if err != nil {
		return modelx.UserCard{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return created, code.OK()
}
