package challenge

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/util/gameday"
)

var (
	normalPack, eventPack = uuid.New(), uuid.New()
	shorts                = map[byte]string{'c': "common", 'r': "rare", 'e': "epic", 'l': "legendary", 'p': "prismatic"}
)

// at is a moment in Thailand in December 2026, where the 7th is a Monday.
func at(day, hour, minute int) time.Time {
	return time.Date(2026, 12, day, hour, minute, 0, 0, gameday.Zone)
}

// opened is a pack like "ccrel", every card another one unless changed after.
func opened(moment time.Time, cards string) (pulls []Pull) {
	for i := range cards {
		pulls = append(pulls, Pull{PackID: normalPack, CardID: uuid.New(), Name: fmt.Sprintf("%c card", 'A'+i%26), Rarity: shorts[cards[i]], PulledAt: moment})
	}
	return pulls
}

func countsOf(player Player, now time.Time) map[string]int64 {
	player.Packs = map[uuid.UUID]PackInfo{
		normalPack: {CardsPerPull: 5, Cost: 100},
		eventPack:  {CardsPerPull: 5, Cost: 150, IsEvent: true},
	}
	return countPlayer(World{}, player, now)
}

func expect(t *testing.T, counts, want map[string]int64) {
	t.Helper()
	for count, value := range want {
		if counts[count] != value {
			t.Errorf("%s: got %d, want %d", count, counts[count], value)
		}
	}
}

func TestContentsOfAPack(t *testing.T) {
	for cards, want := range map[string]map[string]int64{
		"ccccc": {"all_core_packs": 1, "stairs_up": 0, "stairs_down": 0, "dry_run": 1, "pulled_core_500": 5},
		"cccrr": {"full_house": 1, "stairs_up": 1, "stairs_down": 0, "rainbow": 0},
		"lrccc": {"first_card": 1, "last_card": 0, "stairs_down": 1, "lucky_starts": 1, "dry_run": 0, "max_eternals": 0},
		"crelp": {"rainbow": 1, "double_big": 1, "last_card": 1, "stairs_up": 1, "big_in_day": 2, "lucky_pulls": 2},
		"ccecc": {"sandwich": 1, "aura_two": 0},
		"eeerr": {"aura_two": 1, "aura_three": 1, "full_house": 1},
		"rrrrc": {"flux_four": 1},
	} {
		t.Run(cards, func(t *testing.T) {
			expect(t, countsOf(Player{Pulls: opened(at(9, 21, 0), cards)}, at(10, 21, 0)), want)
		})
	}

	pulls := opened(at(9, 21, 0), "cclpc")
	pulls[0].IsNew = true
	pulls[1].CardID = pulls[0].CardID
	pulls[2].IsPity, pulls[3].IsPity = true, true
	pulls[2].Name, pulls[3].Name, pulls[4].Name = "Ann", "Abe", "Bob"
	expect(t, countsOf(Player{Pulls: pulls}, at(10, 21, 0)), map[string]int64{
		"one_new": 1, "no_new": 0, "twins": 1, "pity_zenith": 1, "pity_eternals": 1, "lucky_pulls": 0, "same_letter": 1, "same_card": 2,
	})
}

func TestOpeningPacks(t *testing.T) {
	ten := opened(at(9, 12, 30), "ccccccccccccccccccccccccccccccccccccccccccccccccccc"[:50])
	pulls := slices.Concat(
		opened(at(1, 2, 30), "ccccl"),
		opened(at(2, 5, 0), "ccccp"),
		ten,
		opened(at(9, 19, 55), "ccccc"),
		opened(at(9, 20, 5), "ccccc"),
	)
	expect(t, countsOf(Player{Pulls: pulls}, at(20, 21, 0)), map[string]int64{
		"packs": 14, "spent_1000": 1400, "spree": 1100, "ten": 1, "ten_10": 1, "single_25": 4, "packs_in_day": 11,
		"night_packs": 1, "morning_packs": 1, "lunch": 10, "last_call": 1, "reset_days": 1, "comeback": 1,
		"first_days": 1, "back_to_back": 1, "dry_run": 12, "same_pack": 14, "pack_kinds": 1, "event_25": 0,
	})

	var daily []Pull
	for day := 7; day <= 13; day++ {
		daily = append(daily, opened(at(day, 21, day), "ccccc")...)
	}
	daily[0].PackID, daily[1].PackID, daily[2].PackID, daily[3].PackID, daily[4].PackID = eventPack, eventPack, eventPack, eventPack, eventPack
	expect(t, countsOf(Player{Pulls: daily}, at(20, 21, 0)), map[string]int64{
		"days_7": 7, "clockwork": 7, "whole_week": 7, "monday": 1, "friday": 1, "weekends": 1, "event_25": 1, "spent_1000": 750, "pack_kinds": 2,
	})
}

func TestDays(t *testing.T) {
	day := func(n int, checkedIn ...time.Time) Day {
		out := Day{Day: time.Date(2026, 12, n, 0, 0, 0, 0, time.UTC)}
		if len(checkedIn) > 0 {
			out.CheckedInAt = &checkedIn[0]
		}
		return out
	}
	player := Player{
		Days: []Day{day(1, at(1, 20, 0)), day(2, at(3, 19, 30)), day(3, at(3, 22, 0)), day(10), day(11), day(12), day(13)},
		// Opened on the game day of the 13th, which is still going on.
		Pulls:       opened(at(13, 21, 0), "ccccc"),
		MissionDays: []time.Time{day(1).Day, day(2).Day, day(9).Day},
	}
	expect(t, countsOf(player, at(13, 22, 0)), map[string]int64{
		"payday": 1, "late": 1, "streak": 3, "streak_lost": 1, "no_spend": 3, "days_played": 7, "mission_days": 3, "missions_7": 2,
	})
	// Yesterday's streak can still be kept today.
	expect(t, countsOf(player, at(4, 21, 0)), map[string]int64{"streak_lost": 0})
}

func TestEchoPicks(t *testing.T) {
	friend, stranger := uuid.New(), uuid.New()
	all := []string{"common", "rare", "prismatic", "common", "epic"}
	spot := func(n int32) *int32 { return &n }
	pick := func(rarity string, owner *uuid.UUID, n int32, left time.Duration) Pick {
		return Pick{CardID: uuid.New(), Rarity: rarity, Rarities: all, Owner: owner, Spot: spot(n), PickedAt: at(9, 21, 0), ExpiresAt: at(9, 21, 0).Add(left)}
	}
	player := Player{
		Friends:       []uuid.UUID{friend},
		Picks:         []Pick{pick("prismatic", &friend, 1, time.Hour), pick("prismatic", &stranger, 1, 5*time.Minute), pick("common", nil, 1, time.Hour), pick("common", nil, 4, time.Hour)},
		GivenRarities: []string{"legendary", "common"},
		Coin:          0,
	}
	player.Picks[0].IsNew = true
	expect(t, countsOf(player, at(9, 22, 0)), map[string]int64{
		"echo_picks": 4, "best_picks": 2, "worst_picks": 2, "echo_best_row": 2, "echo_worst_row": 2, "echo_eternals": 2, "echo_friend": 1,
		"echo_daily": 2, "echo_late": 1, "echo_spot": 3, "echo_spots": 2, "echo_new": 1, "echo_dup": 3, "picked_from": 2, "given_big": 1,
		"tickets_out": 1, "broke": 0,
	})

	alike := Pick{Rarity: "common", Rarities: []string{"common", "common"}, PickedAt: at(9, 21, 0), ExpiresAt: at(10, 21, 0)}
	expect(t, countsOf(Player{Picks: []Pick{alike}}, at(9, 22, 0)), map[string]int64{"best_picks": 0, "worst_picks": 0})
}

func TestLevels(t *testing.T) {
	card := Card{ID: uuid.New(), Name: "Levi", Rarity: "common", Level: 5}
	pulls := opened(at(9, 21, 0), "ccccccc")
	for i := range pulls {
		pulls[i].CardID = card.ID
	}
	expect(t, countsOf(Player{Cards: []Card{card, {ID: uuid.New(), Name: "Bo", Rarity: "rare", Level: 2}}, Pulls: pulls}, at(10, 21, 0)), map[string]int64{
		"overflow": 2, "level_2": 2, "max_cards": 1, "level_core": 1, "max_eternals": 0,
	})
}

func TestCountCards(t *testing.T) {
	anime := uuid.New()
	expect(t, countCards([]Card{
		{Name: "Levi Ackerman", Rarity: "prismatic", AnimeID: anime},
		{Name: "Mikasa Ackerman", Rarity: "common", AnimeID: anime, Event: "halloween"},
		{Name: "L", Rarity: "common", AnimeID: uuid.New()},
		{Name: "Annie", Rarity: "rare", AnimeID: anime},
	}), map[string]int64{
		"cards": 4, "core": 2, "eternal": 1, "zenith": 0, "animes": 2, "rarities": 3, "events": 1, "event:halloween": 1, "anime:" + anime.String(): 3,
		"family": 2, "one_word": 2, "short_name": 1, "long_name": 0, "double_letters": 1, "alphabet": 3, "one_letter": 2,
	})
}

func testWorld() World {
	world := World{Animes: []Anime{{ID: uuid.New(), Title: "Hunter x Hunter (2011)"}}, Packs: []Pack{{ID: normalPack, Name: "Hunters"}}}
	for i := range 30 {
		card := Card{ID: uuid.New(), Name: fmt.Sprintf("%c Name", 'A'+i%26), Rarity: "common", AnimeID: world.Animes[0].ID}
		if i == 0 {
			card.Rarity = "prismatic"
		}
		world.Cards = append(world.Cards, card)
		world.Packs[0].CardIDs = append(world.Packs[0].CardIDs, card.ID)
	}
	return world
}

func find(statuses []Status, code string) (Status, bool) {
	i := slices.IndexFunc(statuses, func(s Status) bool { return s.Code == code })
	if i < 0 {
		return Status{}, false
	}
	return statuses[i], true
}

func TestEvaluate(t *testing.T) {
	world := testWorld()
	list := evaluate(world, Player{}, Earned{}, at(9, 21, 0))

	if joined, _ := find(list, "new"); !joined.IsEarned || joined.IsClaimed {
		t.Errorf("a new player: %+v", joined)
	}
	// The game has 30 cards of one anime, so these cannot be done yet.
	for _, code := range []string{"cards_50", "superfan_" + world.Animes[0].ID.String(), "event_halloween", "halloween", "finished_3", "legendary"} {
		if _, shown := find(list, code); shown {
			t.Errorf("%s is impossible and must not be shown", code)
		}
	}
	fan, shown := find(list, "anime_"+world.Animes[0].ID.String())
	if shown != hasAnimeAndEvents || (shown && fan.Label != "Hunter x Hunter Fan") {
		t.Errorf("fan: %+v", fan)
	}

	everything := evaluate(world, Player{Cards: world.Cards}, Earned{"cards_10": true, "cards_50": false}, at(9, 21, 0))
	master, _ := find(everything, normalPack.String())
	if !master.IsEarned || master.Goal != 30 || master.Label != "Hunters Master" {
		t.Errorf("master: %+v", master)
	}
	if done, _ := find(everything, "cards_10"); !done.IsClaimed {
		t.Error("claimed stays claimed")
	}
	if kept, shown := find(everything, "cards_50"); !shown || !kept.IsEarned || kept.Progress != kept.Goal {
		t.Errorf("done once stays done: %+v", kept)
	}
	if titles, _ := find(everything, "titles_3"); !titles.IsEarned {
		t.Errorf("titles: %+v", titles)
	}

	overview := overviewOf(world, Player{Cards: world.Cards[:3]}, list)
	if overview.Cards != (Count{Have: 3, Total: 30}) || overview.Covers.Have != 4 || overview.Covers.Total <= 31 {
		t.Errorf("overview: %+v %+v", overview.Cards, overview.Covers)
	}
}

// A count that nothing adds up would leave its challenge impossible.
func TestCatalogIsComplete(t *testing.T) {
	counts := countPlayer(World{Packs: []Pack{{ID: normalPack, CardIDs: []uuid.UUID{uuid.New()}}}}, Player{
		Cards:         []Card{{Name: "Ann", Rarity: "common", Level: 5}, {Name: "Eve", Rarity: "prismatic", Level: 5}},
		Pulls:         opened(at(1, 21, 0), "ccccl"),
		Picks:         []Pick{{Rarity: "common", Spot: new(int32)}},
		GivenRarities: []string{"common"},
		Days:          []Day{{Day: at(1, 0, 0), CheckedInAt: new(time.Time)}},
	}, at(9, 21, 0))
	counts["titles"] = 0

	seen := map[string]bool{}
	for _, definition := range definitions(testWorld()) {
		if seen[definition.Code] {
			t.Errorf("%s is there twice", definition.Code)
		}
		seen[definition.Code] = true
		if len(definition.Code) > 64 || definition.Goal < 1 || definition.Coin < 1 || definition.Label == "" || definition.How == "" || definition.Icon == "" {
			t.Errorf("incomplete: %+v", definition)
		}
		if _, counted := counts[definition.Count]; definition.Count != "" && !counted && definition.Count[len(definition.Count)-1] != ':' && !slices.Contains([]string{"anime", "event"}, definition.Count[:min(5, len(definition.Count))]) {
			t.Errorf("%s: nothing counts %q", definition.Code, definition.Count)
		}
	}
	if len(catalog) < 200 || !IsReported("poke") || IsReported("packs_100") || IsReported("nonsense") {
		t.Error("catalog")
	}
}

func TestPackTitle(t *testing.T) {
	for want, pack := range map[string]Pack{
		"Naruto Master": {Name: "Naruto"},
		"Believe It!":   {Name: "Naruto", Title: "Believe It!"},
		"Christmas K26": {Name: "Christmas K26", Title: "Santa", IsEvent: true},
	} {
		if got := pack.title(); got != want {
			t.Errorf("title of %+v: got %q, want %q", pack, got, want)
		}
	}
}

func TestPackSteps(t *testing.T) {
	goals := func(size int) (out []int64) {
		for _, step := range stepsOf(Pack{CardIDs: make([]uuid.UUID, size)}) {
			out = append(out, step.Goal)
		}
		return out
	}
	for size, want := range map[int][]int64{8: {2, 4}, 16: {10}, 30: {10, 15}, 45: {10, 12, 23}, 204: {10, 51, 102}} {
		if got := goals(size); !slices.Equal(got, want) {
			t.Errorf("%d cards: got %v, want %v", size, got, want)
		}
	}

	world := testWorld()
	done := evaluate(world, Player{Cards: world.Cards[:10]}, Earned{}, at(9, 21, 0))
	if step, _ := find(done, "start_"+normalPack.String()); !step.IsEarned || step.HasTitle() {
		t.Errorf("10 cards: %+v", step)
	}
	if step, shown := find(done, "half_"+normalPack.String()); !shown || step.IsEarned || step.Progress != 10 {
		t.Errorf("half: %+v", step)
	}
}
