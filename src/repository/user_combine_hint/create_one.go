package usercombinehint

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	. "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/table"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

func (r *Repository) CreateOne(ctx context.Context, userID, setCardID uuid.UUID) error {
	_, err := UserCombineHint.INSERT(UserCombineHint.UserID, UserCombineHint.SetCardID).
		MODEL(model.UserCombineHint{UserID: userID, SetCardID: setCardID}).
		ExecContext(ctx, r.db)
	return trace.Wrap(err)
}
