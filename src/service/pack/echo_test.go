package pack

import (
	"testing"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	echorepo "github.com/zakiverse/zakiverse-api/src/repository/echo"
)

func cardsOf(rarities ...model.CardRarity) []CardDetail {
	cards := make([]CardDetail, len(rarities))
	for i, rarity := range rarities {
		cards[i].Card.Rarity = rarity
		cards[i].Weight = 1
	}
	return cards
}

func TestIsBigPull(t *testing.T) {
	const c, e, l, p = model.CardRarity_Common, model.CardRarity_Epic, model.CardRarity_Legendary, model.CardRarity_Prismatic

	if isBigPull(cardsOf(c, e, e)) {
		t.Error("an epic is not big")
	}
	if !isBigPull(cardsOf(c, l)) || !isBigPull(cardsOf(p, c)) {
		t.Error("a legendary or prismatic is big")
	}
}

func TestRollPack(t *testing.T) {
	const c, e = model.CardRarity_Common, model.CardRarity_Epic
	rates := map[string]float64{c.String(): 0.9, e.String(): 0.1, model.CardRarity_Prismatic.String(): 0.5}

	cards := rollPack(cardsOf(c, e), rates, 5)
	if len(cards) != 5 {
		t.Fatalf("want 5 cards, got %d", len(cards))
	}
	for _, card := range cards {
		if card.Card.Rarity != c && card.Card.Rarity != e {
			t.Errorf("rolled a rarity the pack does not have: %q", card.Card.Rarity)
		}
	}
	if got := rollPack(nil, rates, 5); got != nil {
		t.Errorf("an empty pack gives nothing, got %v", got)
	}
}

func TestSelectEchoes(t *testing.T) {
	detail := func(player *uuid.UUID, isBig bool) echorepo.Detail {
		var out echorepo.Detail
		out.ID = uuid.New()
		out.UserID = player
		out.IsBigPull = isBig
		return out
	}
	busy, quiet := uuid.New(), uuid.New()
	today := time.Now()
	daily := detail(nil, false)
	daily.DailyOn = &today

	// Newest first: the busy player opened 60, then the quiet one's pack, then an old big pull.
	var open []echorepo.Detail
	for range 60 {
		open = append(open, detail(&busy, false))
	}
	small, big := detail(&quiet, false), detail(&busy, true)
	open = append(open, small, daily, big)

	got := selectEchoes(open)
	if len(got) != maxEchoesPerPlayer+3 {
		t.Fatalf("want %d echoes, got %d", maxEchoesPerPlayer+3, len(got))
	}
	if got[0].ID != daily.ID || got[len(got)-2].ID != small.ID || got[len(got)-1].ID != big.ID {
		t.Error("want the daily one first and the rest newest first")
	}

	open = nil
	for range maxEchoes {
		player := uuid.New()
		open = append(open, detail(&player, false), detail(&player, false))
	}
	got = selectEchoes(append(open, big))
	if len(got) != maxEchoes || got[maxEchoes-1].ID != big.ID {
		t.Error("a full list still has room for a big pull")
	}
}

func TestDrawPacks(t *testing.T) {
	packs := make([]modelx.Pack, 7)
	for i := range packs {
		packs[i].ID = uuid.New()
	}
	distinct := func(drawn []modelx.Pack) int {
		seen := make(map[uuid.UUID]bool)
		for _, pack := range drawn {
			seen[pack.ID] = true
		}
		return len(seen)
	}

	if got := drawPacks(packs, 5); len(got) != 5 || distinct(got) != 5 {
		t.Errorf("want 5 different packs, got %d of %d", distinct(got), len(got))
	}
	if got := drawPacks(packs[:3], 5); len(got) != 5 || distinct(got) != 3 {
		t.Errorf("want 5 packs from all 3, got %d of %d", distinct(got), len(got))
	}
	if got := drawPacks(nil, 5); len(got) != 0 {
		t.Errorf("no packs give nothing, got %d", len(got))
	}
}
