package userprofile

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	cardrepo "github.com/zakiverse/zakiverse-api/src/repository/card"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CollectionPack struct {
	packrepo.WithCardCount

	CardIDs []uuid.UUID
}

// Collection is every card and pack players can get, and what one player has.
type Collection struct {
	Cards []cardrepo.InPack
	Packs []CollectionPack
	// Levels has only the cards the player owns.
	Levels map[uuid.UUID]int32
}

func (s *Service) FindCollection(ctx context.Context, identifier string) (Collection, code.I) {
	account, codeErr := s.FindAccount(ctx, identifier)
	if !codeErr.OK() {
		return Collection{}, codeErr
	}
	collection, err := s.collection(ctx, account.ID)
	if err != nil {
		return Collection{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return collection, code.OK()
}

func (s *Service) collection(ctx context.Context, userID uuid.UUID) (Collection, error) {
	released, err := s.repository.Pack.FindAllReleased(ctx, nil)
	if err != nil || len(released) == 0 {
		return Collection{}, trace.Wrap(err)
	}
	ids := make([]uuid.UUID, len(released))
	for i, pack := range released {
		ids[i] = pack.ID
	}
	packs, err := s.repository.Pack.FindAll(ctx, packrepo.FindAllParam{Pagination: pagination.New().SetPageSize(int64(len(ids))), IDs: ids})
	if err != nil {
		return Collection{}, trace.Wrap(err)
	}
	rows, err := s.repository.Card.FindAllByPacks(ctx, ids)
	if err != nil {
		return Collection{}, trace.Wrap(err)
	}

	var out Collection
	cardIDs := map[uuid.UUID][]uuid.UUID{}
	seen := map[uuid.UUID]bool{}
	var unique []uuid.UUID
	for _, row := range rows {
		cardIDs[row.PackID] = append(cardIDs[row.PackID], row.Card.ID)
		if !seen[row.Card.ID] {
			seen[row.Card.ID] = true
			unique = append(unique, row.Card.ID)
			out.Cards = append(out.Cards, row)
		}
	}
	for _, pack := range packs.Data {
		if pack.TotalCards > 0 {
			out.Packs = append(out.Packs, CollectionPack{WithCardCount: pack, CardIDs: cardIDs[pack.ID]})
		}
	}
	out.Levels, err = s.repository.UserCard.FindLevels(ctx, userID, unique)
	return out, trace.Wrap(err)
}
