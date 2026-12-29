package challenge

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// SetStatus is what a player may know about a set.
type SetStatus struct {
	Code  string
	Title string
	Gives string
	// Anime is nil for a set that crosses them. That is for the player to find out.
	Anime    *Anime
	Size     int
	Owned    int
	IsSolved bool
	Hints    []string
	// CanHint tells if there is a card left that a hint may name.
	CanHint bool
}

type SetsPayload struct {
	Sets      []SetStatus
	HintPrice int32
}

// FindSets returns the sets that can be solved with the cards in the game.
func (s *Service) FindSets(ctx context.Context, userID uuid.UUID) (SetsPayload, code.I) {
	sets, err := s.findOpenSets(ctx, userID)
	if err != nil {
		return SetsPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	cards, err := s.findNormalCards(ctx, userID, nil)
	if err != nil {
		return SetsPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	known, err := s.findHints(ctx, userID)
	if err != nil {
		return SetsPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	payload := SetsPayload{HintPrice: hintPrice}
	for _, set := range sets {
		hints := set.hints(known)
		payload.Sets = append(payload.Sets, SetStatus{
			Code:     set.Code,
			Title:    set.Title,
			Gives:    set.Gives,
			Anime:    set.anime(),
			Size:     len(set.Cards),
			Owned:    set.countIn(cards),
			IsSolved: set.isSolved,
			Hints:    hints,
			CanHint:  !set.isSolved && len(hints) < set.maxHints(),
		})
	}
	return payload, code.OK()
}

type openSet struct {
	Set
	isSolved bool
}

// findOpenSets leaves out sets with a card that no opened pack has, unless the
// player solved them before.
func (s *Service) findOpenSets(ctx context.Context, userID uuid.UUID) (out []openSet, err error) {
	world, err := s.loadWorld(ctx)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	earned, err := s.loadEarned(ctx, userID)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	normal := normalCards(world.Cards)
	for _, set := range world.Sets {
		_, isSolved := earned[set.Code]
		if isSolved || set.countIn(normal) == len(set.Cards) {
			out = append(out, openSet{Set: set, isSolved: isSolved})
		}
	}
	return out, nil
}

func (s *Service) findOpenSet(ctx context.Context, userID uuid.UUID, setCode string) (openSet, code.I) {
	sets, err := s.findOpenSets(ctx, userID)
	if err != nil {
		return openSet{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	for _, set := range sets {
		if set.Code == setCode {
			return set, code.OK()
		}
	}
	return openSet{}, code.ModelNotFound.Err()
}

// findNormalCards returns the characters a player owns, or only those among ids.
func (s *Service) findNormalCards(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (map[character]bool, error) {
	cards, err := s.findOwnCards(ctx, userID, ids)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	return normalCards(cards), nil
}

func (s *Service) findOwnCards(ctx context.Context, userID uuid.UUID, ids []uuid.UUID) (cards []Card, err error) {
	rows, err := s.repository.UserCard.FindAllCards(ctx, userID)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	wanted := make(map[uuid.UUID]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}
	for _, row := range rows {
		if ids == nil || wanted[row.Card.ID] {
			cards = append(cards, cardOf(row.Card, row.CardTag, row.Level))
		}
	}
	return cards, nil
}

func (s *Service) findHints(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]bool, error) {
	rows, err := s.repository.UserCombineHint.FindAllByUser(ctx, userID)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	known := make(map[uuid.UUID]bool, len(rows))
	for _, row := range rows {
		known[row.SetCardID] = true
	}
	return known, nil
}
