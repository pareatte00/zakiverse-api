package packpool

import (
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/validator"
)

// checkRotationDay rejects day 0 for a monthly pool; it only means Sunday.
func checkRotationDay(rotationType model.RotationType, day *int32) code.I {
	if rotationType == model.RotationType_Monthly && day != nil && *day < 1 {
		return code.HttpBadRequest.Err().WithFields(validator.FieldError{
			Field:           PackPool.RotationDay.Name(),
			RejectedValue:   *day,
			Rule:            "min",
			ConstraintValue: "1",
		})
	}
	return code.OK()
}
