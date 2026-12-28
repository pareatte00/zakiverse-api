package friend

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const maxFound = 20

// Search finds other players by a part of their name.
func (s *Service) Search(ctx context.Context, userID uuid.UUID, search string) ([]Player, code.I) {
	accounts, err := s.repository.Account.FindAllByUsername(ctx, search, userID, maxFound)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	known, codeErr := s.FindAll(ctx, userID)
	if !codeErr.OK() {
		return nil, codeErr
	}

	status := make(map[uuid.UUID]Status, len(known))
	for _, player := range known {
		status[player.Account.ID] = player.Status
	}
	looks, err := s.userProfile.FindLooks(ctx, accounts)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	players := make([]Player, len(accounts))
	for i, look := range looks {
		players[i] = Player{Look: look, Status: StatusNone}
		if found, ok := status[look.Account.ID]; ok {
			players[i].Status = found
		}
	}
	return players, code.OK()
}
