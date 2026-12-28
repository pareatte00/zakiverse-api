package challenge

import (
	"testing"

	"github.com/google/uuid"
)

func TestOverviewSplitsCardsByRarity(t *testing.T) {
	core, flux, eternal := uuid.New(), uuid.New(), uuid.New()
	world := World{Cards: []Card{{ID: core, Rarity: "common"}, {ID: flux, Rarity: "rare"}, {ID: uuid.New(), Rarity: "rare"}, {ID: eternal, Rarity: "prismatic"}}}
	player := Player{Cards: []Card{{ID: core, Rarity: "common"}, {ID: flux, Rarity: "rare"}}}

	got := overviewOf(world, player, nil).Rarities
	want := map[string]Count{"common": {1, 1}, "rare": {1, 2}, "epic": {}, "legendary": {}, "prismatic": {0, 1}}
	for rarity, count := range want {
		if have, ok := got[rarity]; !ok || have != count {
			t.Errorf("%s: got %v, want %v", rarity, have, count)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d rarities, want %d", len(got), len(want))
	}
}
