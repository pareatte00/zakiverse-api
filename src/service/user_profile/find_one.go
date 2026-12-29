package userprofile

import (
	"context"
	"slices"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	usercardrepo "github.com/zakiverse/zakiverse-api/src/repository/user_card"
	"github.com/zakiverse/zakiverse-api/src/service/challenge"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const (
	maxShowcaseCards = 3
	maxBestCards     = 3
)

type OwnedCard = usercardrepo.WithCard

// ShowcaseCard is a favorite card and its spot on the profile, from 0.
type ShowcaseCard struct {
	OwnedCard

	Spot int
}

type Detail struct {
	Look

	// Showcase are the favorite cards in order. The same card may be in it twice.
	Showcase []ShowcaseCard
	// Best are the rarest cards the player has.
	Best     []OwnedCard
	Overview challenge.Overview
}

// FindOne returns the profile of a player, by account id or by name.
func (s *Service) FindOne(ctx context.Context, identifier string) (Detail, code.I) {
	account, codeErr := s.FindAccount(ctx, identifier)
	if !codeErr.OK() {
		return Detail{}, codeErr
	}
	detail, err := s.detail(ctx, account)
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return detail, code.OK()
}

func (s *Service) FindAccount(ctx context.Context, identifier string) (modelx.Account, code.I) {
	find := func() (modelx.Account, bool, error) {
		if id, err := uuid.Parse(identifier); err == nil {
			return s.repository.Account.FindOneById(ctx, id)
		}
		return s.repository.Account.FindOneByUsername(ctx, identifier)
	}
	account, found, err := find()
	if err != nil {
		return modelx.Account{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return modelx.Account{}, code.ModelNotFound.Err()
	}
	return account, code.OK()
}

func (s *Service) detail(ctx context.Context, account modelx.Account) (Detail, error) {
	looks, err := s.FindLooks(ctx, []modelx.Account{account})
	if err != nil {
		return Detail{}, trace.Wrap(err)
	}
	cards, err := s.repository.UserCard.FindAllCards(ctx, account.ID)
	if err != nil {
		return Detail{}, trace.Wrap(err)
	}
	overview, err := s.challenge.Overview(ctx, account.ID)
	if err != nil {
		return Detail{}, trace.Wrap(err)
	}

	return Detail{
		Look:     looks[0],
		Showcase: showcaseOf(looks[0].Profile.ShowcaseSpots(), cards),
		Best:     bestOf(cards),
		Overview: overview,
	}, nil
}

// showcaseOf drops the empty spots and the cards that are no longer owned.
func showcaseOf(spots []uuid.UUID, cards []OwnedCard) (out []ShowcaseCard) {
	for spot, id := range spots {
		i := slices.IndexFunc(cards, func(card OwnedCard) bool { return card.Card.ID == id })
		if i >= 0 && spot < maxShowcaseCards {
			out = append(out, ShowcaseCard{OwnedCard: cards[i], Spot: spot})
		}
	}
	return out
}

func bestOf(cards []OwnedCard) []OwnedCard {
	best := slices.Clone(cards)
	slices.SortStableFunc(best, func(a, b OwnedCard) int {
		if byRarity := challenge.RarityRank(b.Card.Rarity.String()) - challenge.RarityRank(a.Card.Rarity.String()); byRarity != 0 {
			return byRarity
		}
		return int(b.Card.Favorite - a.Card.Favorite)
	})
	return best[:min(len(best), maxBestCards)]
}
