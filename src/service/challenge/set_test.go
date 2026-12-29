package challenge

import (
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
)

var (
	sea, sky = Anime{ID: uuid.New(), Title: "Sea"}, Anime{ID: uuid.New(), Title: "Sky"}
	crew     = Set{Code: "combine_crew", Title: "Crew", Gives: "frame", Cards: []SetCard{
		{ID: uuid.New(), Name: "Ann", Anime: sea},
		{ID: uuid.New(), Name: "Bo", Anime: sea},
		{ID: uuid.New(), Name: "Cy", Anime: sea},
	}}
)

func cardIn(anime Anime, name, event string) Card {
	return Card{ID: uuid.New(), Name: name, AnimeID: anime.ID, Event: event, Rarity: "common"}
}

func TestTryTakesExactlyTheCardsOfASet(t *testing.T) {
	ann, bo, cy := cardIn(sea, "Ann", ""), cardIn(sea, "Bo", ""), cardIn(sea, "Cy", "")
	for name, test := range map[string]struct {
		cards  []Card
		belong int
		want   code.Code
	}{
		"all of them":              {cards: []Card{cy, ann, bo}, belong: 3},
		"another version":          {cards: []Card{ann, bo, cardIn(sea, "Cy", "")}, belong: 3},
		"two versions count once":  {cards: []Card{ann, bo, cardIn(sea, "Ann", "")}, belong: 2},
		"same name, another anime": {cards: []Card{ann, bo, cardIn(sky, "Cy", "")}, belong: 2},
		"none":                     {cards: []Card{cardIn(sea, "Di", ""), cardIn(sea, "Ed", ""), cardIn(sky, "Ann", "")}},
		"too few":                  {cards: []Card{ann, bo}, want: code.CombineWrongSize},
		"too many":                 {cards: []Card{ann, bo, cy, cardIn(sea, "Di", "")}, want: code.CombineWrongSize},
		"the same card twice":      {cards: []Card{ann, bo, bo}, want: code.CombineWrongSize},
		"an event card is refused": {cards: []Card{ann, bo, cardIn(sea, "Cy", "christmas")}, want: code.CombineEventCard},
	} {
		t.Run(name, func(t *testing.T) {
			ids := make([]uuid.UUID, len(test.cards))
			for i, card := range test.cards {
				ids[i] = card.ID
			}
			belong, codeErr := crew.try(ids, test.cards)
			if test.want != "" {
				if codeErr.OK() || codeErr.Code() != test.want {
					t.Fatalf("got %v, want %s", codeErr, test.want)
				}
				return
			}
			if !codeErr.OK() || belong != test.belong {
				t.Errorf("got %d (%v), want %d", belong, codeErr, test.belong)
			}
		})
	}

	if _, codeErr := crew.try([]uuid.UUID{ann.ID, bo.ID, cy.ID}, []Card{ann, bo}); codeErr.OK() || codeErr.Code() != code.CombineCardNotOwned {
		t.Errorf("a card that is not owned: got %v", codeErr)
	}
}

func TestHintsStopBeforeTheLastCard(t *testing.T) {
	known := map[uuid.UUID]bool{}
	picked := normalCards([]Card{cardIn(sea, "Ann", "")})

	first, ok := crew.nextHint(known, picked)
	if !ok || first.Name != "Bo" {
		t.Fatalf("got %q, want the first card that is not picked", first.Name)
	}
	known[first.ID] = true
	second, ok := crew.nextHint(known, nil)
	if !ok || second.Name != "Ann" {
		t.Fatalf("got %q, want the next one", second.Name)
	}
	known[second.ID] = true
	if third, ok := crew.nextHint(known, nil); ok {
		t.Errorf("the last card was named: %s", third.Name)
	}
	if hints := crew.hints(known); !slices.Equal(hints, []string{"Ann", "Bo"}) {
		t.Errorf("got %v", hints)
	}
}

func TestSetIsHiddenUntilAllItsCardsAreInTheGame(t *testing.T) {
	isListed := func(world World, earned Earned) bool {
		world.Sets = []Set{crew}
		return slices.ContainsFunc(evaluate(world, Player{}, earned, at(9, 21, 0)), func(status Status) bool { return status.Code == crew.Code })
	}
	cards := []Card{cardIn(sea, "Ann", ""), cardIn(sea, "Bo", "")}

	if isListed(World{Cards: append(slices.Clone(cards), cardIn(sea, "Cy", "new_year"))}, nil) {
		t.Error("listed with a card that only exists for an event")
	}
	if !isListed(World{Cards: append(slices.Clone(cards), cardIn(sea, "Cy", ""))}, nil) {
		t.Error("not listed with all its cards in the game")
	}
	if !isListed(World{Cards: cards}, Earned{crew.Code: true}) {
		t.Error("a solved set must stay")
	}
}

func TestAnimeOfASetThatCrossesThem(t *testing.T) {
	if got := crew.anime(); got == nil || got.ID != sea.ID {
		t.Errorf("got %v, want its anime", got)
	}
	mixed := Set{Cards: []SetCard{{Name: "Ann", Anime: sea}, {Name: "Zed", Anime: sky}}}
	if got := mixed.anime(); got != nil {
		t.Errorf("got %v, which tells too much", got)
	}
}

func TestASetIsReadyWithAllItsCards(t *testing.T) {
	ann, bo, cy := cardIn(sea, "Ann", ""), cardIn(sea, "Bo", ""), cardIn(sea, "Cy", "")
	world := World{Cards: []Card{ann, bo, cy}, Sets: []Set{crew}}
	isReady := func(cards []Card, earned Earned) bool {
		statuses := evaluate(world, Player{Cards: cards}, earned, at(9, 21, 0))
		return slices.ContainsFunc(statuses, func(status Status) bool { return status.Code == crew.Code && status.IsReady })
	}

	if isReady([]Card{ann, bo}, nil) {
		t.Error("ready without one of its cards")
	}
	if isReady([]Card{ann, bo, cardIn(sea, "Cy", "christmas")}, nil) {
		t.Error("ready with an event card")
	}
	if !isReady([]Card{ann, bo, cy}, nil) {
		t.Error("not ready with all of its cards")
	}
	if isReady([]Card{ann, bo, cy}, Earned{crew.Code: false}) {
		t.Error("still ready after it was solved")
	}
}
