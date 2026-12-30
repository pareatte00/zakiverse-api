package challenge

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Groups that the code has to know by name.
const (
	groupAnime    = "Anime and events"
	groupFinished = "Finished packs"
	groupTitles   = "Titles"
	// GroupFrames holds the frames that come with a card. They are no titles.
	GroupFrames = "Frames"
	// GroupSteps holds the coins on the way to owning a whole pack. They are no titles.
	GroupSteps = "Pack steps"
	// GroupCombine holds the sets of cards that belong together.
	GroupCombine = "Combine"
)

// The anime and event challenges, and the event frames, stay out until we know which of them the real
// game gets. Set this to true to bring them back: what players did is kept.
const hasAnimeAndEvents = false

// Definition is one challenge. Doing it also gives its title, except for frames and
// pack steps, and for some a frame, cover or picture of our own.
type Definition struct {
	Code  string `json:"code"`
	Group string `json:"group"`
	Label string `json:"label"`
	How   string `json:"how"`
	Icon  string `json:"icon"`
	// Count names the number that must reach Goal. Empty means the website sees
	// it happen and reports it.
	Count      string `json:"count"`
	Goal       int64  `json:"goal"`
	Coin       int32  `json:"coin"`
	EchoTicket int32  `json:"echo_ticket"`
	// Gives is frame, cover, picture or empty.
	Gives string `json:"gives"`
}

// HasTitle tells if doing it gives a title to wear.
func (d Definition) HasTitle() bool {
	return d.Group != GroupFrames && d.Group != GroupSteps
}

//go:embed catalog.json
var catalogFile []byte

var catalog = func() (out []Definition) {
	if err := json.Unmarshal(catalogFile, &out); err != nil {
		panic(fmt.Sprintf("challenge catalog: %v", err))
	}
	return out
}()

// IsReported tells if the website may say that this one was done.
func IsReported(code string) bool {
	return slices.ContainsFunc(catalog, func(d Definition) bool { return d.Code == code && d.Count == "" })
}

type rarity struct {
	code, name, count string
	// What its first card pays.
	coin int32
}

// From the most common to the rarest.
var rarities = []rarity{
	{"common", "Core", "core", 10},
	{"rare", "Flux", "flux", 10},
	{"epic", "Aura", "aura", 25},
	{"legendary", "Zenith", "zenith", 50},
	{"prismatic", "Eternal", "eternal", 100},
}

var events = []struct{ code, name string }{
	{"new_year", "New Year"},
	{"chinese_new_year", "Chinese New Year"},
	{"valentine", "Valentine"},
	{"songkran", "Songkran"},
	{"halloween", "Halloween"},
	{"loy_krathong", "Loy Krathong"},
	{"christmas", "Christmas"},
}

// "Hunter x Hunter (2011)" is too long for a title.
var yearOfAnime = regexp.MustCompile(`\s*\(.*\)$`)

func shortAnime(title string) string {
	return yearOfAnime.ReplaceAllString(title, "")
}

// stepsOf are the rewards on the way to every card of a pack. A small pack has
// fewer: each step must ask for more than the one before.
func stepsOf(pack Pack) (out []Definition) {
	size := int64(len(pack.CardIDs))
	steps := []struct {
		code, name string
		goal       int64
		coin       int32
	}{
		{"start", "First 10", 10, 50},
		{"quarter", "A quarter", (size + 3) / 4, 150},
		{"half", "Halfway", (size + 1) / 2, 300},
	}

	var before int64
	for _, step := range steps {
		if step.goal <= before || step.goal >= size {
			continue
		}
		before = step.goal
		out = append(out, Definition{
			Code:  step.code + "_" + pack.ID.String(),
			Group: GroupSteps,
			Label: pack.Name + ": " + step.name,
			How:   fmt.Sprintf("Own %d of the %d cards in this pack", step.goal, size),
			Icon:  "/nav/pack-event.svg",
			Count: "pack:" + pack.ID.String(),
			Goal:  step.goal,
			Coin:  step.coin,
		})
	}
	return out
}

// definitions lists every challenge there can be: the fixed ones, and those that
// each anime, event and pack adds by itself.
func definitions(world World) []Definition {
	out := slices.Clone(catalog)
	for _, anime := range world.Animes {
		name, count := shortAnime(anime.Title), "anime:"+anime.ID.String()
		out = append(out,
			Definition{Code: "anime_" + anime.ID.String(), Group: groupAnime, Label: name + " Fan", How: "Own 20 cards from " + name, Icon: "/nav/anime.svg", Count: count, Goal: 20, Coin: 50},
			Definition{Code: "superfan_" + anime.ID.String(), Group: groupAnime, Label: name + " Superfan", How: "Own 50 cards from " + name, Icon: "/nav/anime.svg", Count: count, Goal: 50, Coin: 300, EchoTicket: 1},
		)
	}
	for _, event := range events {
		icon, count := "/event/"+event.code+".svg", "event:"+event.code
		out = append(out,
			Definition{Code: "event_" + event.code, Group: groupAnime, Label: event.name + " Spirit", How: "Own 5 " + event.name + " cards", Icon: icon, Count: count, Goal: 5, Coin: 25},
			Definition{Code: "legend_" + event.code, Group: groupAnime, Label: event.name + " Legend", How: "Own 25 " + event.name + " cards", Icon: icon, Count: count, Goal: 25, Coin: 100},
			Definition{Code: event.code, Group: GroupFrames, Label: event.name + " frame", How: "Own a " + event.name + " card", Icon: icon, Count: count, Goal: 1, Coin: 25, Gives: "frame"},
		)
	}
	for _, r := range rarities {
		article := "a "
		if strings.ContainsAny(r.name[:1], "AEIOU") {
			article = "an "
		}
		out = append(out, Definition{Code: r.code, Group: GroupFrames, Label: r.name + " frame", How: "Own " + article + r.name + " card", Icon: "/nav/" + r.count + ".svg", Count: r.count, Goal: 1, Coin: r.coin, Gives: "frame"})
	}
	for _, pack := range world.Packs {
		out = append(out, Definition{Code: pack.ID.String(), Group: groupFinished, Label: pack.title(), How: "Own every card in " + pack.Name, Icon: "/nav/pack-event.svg", Count: "pack:" + pack.ID.String(), Goal: int64(len(pack.CardIDs)), Coin: 1000, EchoTicket: 3})
	}
	for _, pack := range world.Packs {
		out = append(out, stepsOf(pack)...)
	}
	for _, set := range world.Sets {
		out = append(out, Definition{Code: set.Code, Group: GroupCombine, Label: set.Title, How: fmt.Sprintf("Combine %d cards that belong together", len(set.Cards)), Icon: "/nav/combine.svg", Count: set.count(), Goal: 1, Gives: set.Gives})
	}
	if !hasAnimeAndEvents {
		out = slices.DeleteFunc(out, func(d Definition) bool {
			// The last one asks to wear an event frame.
			return d.Group == groupAnime || strings.HasPrefix(d.Count, "event:") || d.Code == "festive"
		})
	}
	return out
}
