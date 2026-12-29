package friend

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	accountrepo "github.com/zakiverse/zakiverse-api/src/repository/account"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type SearchResult struct {
	Data       []Player
	Pagination pagination.Param
}

// Search finds other players by a part of their name, or all of them without one.
func (s *Service) Search(ctx context.Context, userID uuid.UUID, search *string, page pagination.Param) (SearchResult, code.I) {
	found, err := s.repository.Account.FindAllOthers(ctx, accountrepo.FindAllOthersParam{Pagination: page, ExceptID: userID, Search: search})
	if err != nil {
		return SearchResult{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	known, codeErr := s.FindAll(ctx, userID)
	if !codeErr.OK() {
		return SearchResult{}, codeErr
	}

	status := make(map[uuid.UUID]Status, len(known))
	for _, player := range known {
		status[player.Account.ID] = player.Status
	}
	looks, err := s.userProfile.FindLooks(ctx, found.Data)
	if err != nil {
		return SearchResult{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	players := make([]Player, len(looks))
	for i, look := range looks {
		players[i] = Player{Look: look, Status: StatusNone}
		if known, ok := status[look.Account.ID]; ok {
			players[i].Status = known
		}
	}
	return SearchResult{Data: players, Pagination: found.Pagination}, code.OK()
}
