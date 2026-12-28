package friend

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// FindAll returns everybody the player is friends with or has a request from or to.
func (s *Service) FindAll(ctx context.Context, userID uuid.UUID) ([]Player, code.I) {
	rows, err := s.repository.Friendship.FindAllByUser(ctx, userID)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	accounts := make([]modelx.Account, len(rows))
	for i, row := range rows {
		accounts[i] = row.Account
	}
	looks, err := s.userProfile.FindLooks(ctx, accounts)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	players := make([]Player, len(rows))
	for i, row := range rows {
		players[i] = Player{Look: looks[i], Status: statusOf(row.Friendship, userID)}
	}
	return players, code.OK()
}
