package cardtag

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	cardtagrepo "github.com/zakiverse/zakiverse-api/src/repository/card_tag"
	pgerror "github.com/zakiverse/zakiverse-api/src/repository/pg_error"
	"github.com/zakiverse/zakiverse-api/util/trace"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

type CreateOneParam struct {
	Name  string
	Event *model.CardEvent
}

func (s *Service) CreateOne(ctx context.Context, param CreateOneParam) (modelx.CardTag, code.I) {
	name := normalizeName(param.Name)

	created, err := s.repository.CardTag.CreateOne(ctx, cardtagrepo.CreateOneParam{
		Name:  name,
		Event: param.Event,
	})
	if pgerror.IsUniqueViolation(err) {
		return modelx.CardTag{}, code.DbConstraintUnique.Err().WithFields(validator.FieldError{
			Field:         CardTag.Name.Name(),
			RejectedValue: name,
		})
	}
	if err != nil {
		return modelx.CardTag{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return created, code.OK()
}
