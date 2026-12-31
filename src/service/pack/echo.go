package pack

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	echorepo "github.com/zakiverse/zakiverse-api/src/repository/echo"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	"github.com/zakiverse/zakiverse-api/util/random"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const (
	echoLifetime = 24 * time.Hour
	// Below this the pick would be close to choosing the card.
	minEchoCards = 3
	// How many packs the game opens for everybody each day.
	dailyEchoes = 5
)

// createEchoes shares every pack of an opening with the other players.
func (s *Service) createEchoes(ctx context.Context, txRepo *repository.Repository, userID, packID uuid.UUID, pulled []PulledCard, cardsPerPack int32) error {
	if cardsPerPack < minEchoCards {
		return nil
	}

	expiresAt := time.Now().Add(echoLifetime)
	for chunk := range slices.Chunk(pulled, int(cardsPerPack)) {
		cards := make([]CardDetail, len(chunk))
		for i, card := range chunk {
			cards[i] = card.Card
		}
		if err := txRepo.Echo.CreateOne(ctx, echorepo.CreateOneParam{
			UserID:    &userID,
			PackID:    packID,
			IsBigPull: isBigPull(cards),
			ExpiresAt: expiresAt,
			CardIDs:   cardIDsOf(cards),
		}); err != nil {
			return trace.Wrap(err)
		}
	}
	return nil
}

// ensureDailyEchoes opens packs for everybody, dailyEchoes of them per game day,
// so there is something to pick even when nobody plays. They can be packs that
// are closed by now, which is how players still get those cards. The first
// player to look that day makes them.
func (s *Service) ensureDailyEchoes(ctx context.Context, now time.Time) error {
	today := gameday.Date(now)
	made, err := s.repository.Echo.CountDaily(ctx, today)
	if err != nil || made >= dailyEchoes {
		return trace.Wrap(err)
	}

	packs, err := s.findReleased(ctx)
	if err != nil {
		return trace.Wrap(err)
	}
	cardsOf := make(map[uuid.UUID][]CardDetail, len(packs))
	usable := make([]modelx.Pack, 0, len(packs))
	for _, pack := range packs {
		if pack.CardsPerPull < minEchoCards {
			continue
		}
		cards, err := s.repository.PackCard.FindAllByPack(ctx, pack.ID)
		if err != nil {
			return trace.Wrap(err)
		}
		if len(rollPack(cards, pack.PackConfig().RarityRates, 1)) == 0 {
			continue
		}
		cardsOf[pack.ID] = cards
		usable = append(usable, pack)
	}

	return trace.Wrap(s.repository.TxFunc(ctx, func(txRepo *repository.Repository) error {
		for i, pack := range drawPacks(usable, dailyEchoes) {
			slot := int32(i)
			cards := rollPack(cardsOf[pack.ID], pack.PackConfig().RarityRates, int(pack.CardsPerPull))
			if err := txRepo.Echo.CreateOne(ctx, echorepo.CreateOneParam{
				DailyOn:   &today,
				DailySlot: &slot,
				PackID:    pack.ID,
				IsBigPull: isBigPull(cards),
				ExpiresAt: gameday.End(now),
				CardIDs:   cardIDsOf(cards),
			}); err != nil {
				return trace.Wrap(err)
			}
		}
		return nil
	}))
}

// findReleased returns every pack that is open now or was before.
func (s *Service) findReleased(ctx context.Context) ([]modelx.Pack, error) {
	current, err := s.findCurrent(ctx)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	ids := make([]uuid.UUID, len(current))
	for i, pack := range current {
		ids[i] = pack.ID
	}
	packs, err := s.repository.Pack.FindAllReleased(ctx, ids)
	return packs, trace.Wrap(err)
}

// drawPacks picks count packs at random. None comes twice before all others came once.
func drawPacks(packs []modelx.Pack, count int) []modelx.Pack {
	if len(packs) == 0 {
		return nil
	}

	out := make([]modelx.Pack, 0, count+len(packs))
	for len(out) < count {
		for _, i := range random.Perm(len(packs)) {
			out = append(out, packs[i])
		}
	}
	return out[:count]
}

// rollPack draws a pack by its rates alone, without anybody's pity. It returns
// nothing for a pack without cards.
func rollPack(cards []CardDetail, rarityRates map[string]float64, count int) []CardDetail {
	byRarity := groupByRarity(cards)
	rates := availableRates(rarityRates, byRarity)
	if len(rates) == 0 {
		return nil
	}

	out := make([]CardDetail, count)
	for i := range out {
		rarity, _ := rollRarity(rates, nil, nil)
		out[i], _ = rollCard(byRarity[rarity])
	}
	return out
}

func cardIDsOf(cards []CardDetail) []uuid.UUID {
	ids := make([]uuid.UUID, len(cards))
	for i, card := range cards {
		ids[i] = card.CardID
	}
	return ids
}

// isBigPull tells if a card is at least legendary, which the other players hear about.
func isBigPull(cards []CardDetail) bool {
	legendary := slices.Index(rarities, model.CardRarity_Legendary.String())
	return slices.ContainsFunc(cards, func(card CardDetail) bool {
		return slices.Index(rarities, card.Card.Rarity.String()) >= legendary
	})
}
