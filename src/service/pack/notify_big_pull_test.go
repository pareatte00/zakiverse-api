package pack

import (
	"testing"

	"github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
)

func pulledCard(name string, rarity model.CardRarity) PulledCard {
	var card PulledCard
	card.Card.Card.Name = name
	card.Card.Card.Rarity = rarity
	return card
}

func TestBigPullMessage(t *testing.T) {
	core := pulledCard("Core", model.CardRarity_Common)
	aura := pulledCard("Aura", model.CardRarity_Epic)
	zenith := pulledCard("Zenith", model.CardRarity_Legendary)
	eternal := pulledCard("Eternal", model.CardRarity_Prismatic)

	for name, test := range map[string]struct {
		cards       []PulledCard
		title, body string
	}{
		"nothing big":           {cards: []PulledCard{core, aura}},
		"only a Zenith":         {cards: []PulledCard{core, zenith}},
		"Eternal with a Zenith": {[]PulledCard{zenith, core, eternal}, "zaki pulled Eternal", "An Eternal! It is in Echo Pick for the next 24 hours."},
		"two Eternals":          {[]PulledCard{eternal, zenith, eternal}, "zaki pulled Eternal and 1 more", "An Eternal! It is in Echo Pick for the next 24 hours."},
	} {
		first, count := findEternals(test.cards)
		if count == 0 {
			if test.title != "" {
				t.Errorf("%s: no message", name)
			}
			continue
		}
		if test.title == "" {
			t.Errorf("%s: a message", name)
			continue
		}
		if got := bigPullMessage("zaki", first, count); got.Title != test.title || got.Body != test.body {
			t.Errorf("%s: got %q, %q", name, got.Title, got.Body)
		}
	}
}
