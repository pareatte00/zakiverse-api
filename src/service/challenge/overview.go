package challenge

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type Count struct {
	Have  int
	Total int
}

// Overview is how much a player has of everything.
type Overview struct {
	Statuses []Status

	Cards Count
	// Rarities are the cards split by rarity. Every rarity is in it.
	Rarities   map[string]Count
	Challenges Count
	// Claimable is how many rewards wait.
	Claimable int
	// Every card is a picture and a cover, and every pack is a cover.
	Pictures Count
	Covers   Count
	Frames   Count
	Titles   Count
}

func (s *Service) Overview(ctx context.Context, userID uuid.UUID) (Overview, error) {
	now := time.Now()
	earned, err := s.loadEarned(ctx, userID)
	if err != nil {
		return Overview{}, trace.Wrap(err)
	}
	world, err := s.loadWorld(ctx)
	if err != nil {
		return Overview{}, trace.Wrap(err)
	}
	player, err := s.loadPlayer(ctx, userID, now)
	if err != nil {
		return Overview{}, trace.Wrap(err)
	}
	return overviewOf(world, player, evaluate(world, player, earned, now)), nil
}

func overviewOf(world World, player Player, statuses []Status) Overview {
	out := Overview{Statuses: statuses, Rarities: map[string]Count{}}
	for _, r := range rarities {
		out.Rarities[r.code] = Count{}
	}

	owned := map[uuid.UUID]bool{}
	for _, card := range player.Cards {
		owned[card.ID] = true
	}
	for _, card := range world.Cards {
		out.Cards.add(owned[card.ID])
		count := out.Rarities[card.Rarity]
		count.add(owned[card.ID])
		out.Rarities[card.Rarity] = count
	}
	out.Pictures, out.Covers = out.Cards, out.Cards
	for _, pack := range world.Packs {
		out.Covers.add(slices.ContainsFunc(pack.CardIDs, func(id uuid.UUID) bool { return owned[id] }))
	}

	for _, status := range statuses {
		out.Challenges.add(status.IsEarned)
		if status.IsEarned && !status.IsClaimed {
			out.Claimable++
		}
		if status.Group != GroupFrames {
			out.Titles.add(status.IsEarned)
		}
		switch status.Gives {
		case "picture":
			out.Pictures.add(status.IsEarned)
		case "cover":
			out.Covers.add(status.IsEarned)
		case "frame":
			out.Frames.add(status.IsEarned)
		}
	}
	return out
}

func (c *Count) add(has bool) {
	c.Total++
	if has {
		c.Have++
	}
}

// Definitions finds challenges by code, for the titles that players wear.
func (s *Service) Definitions(ctx context.Context, codes []string) (map[string]Definition, error) {
	out := map[string]Definition{}
	pick := func(from []Definition) {
		for _, definition := range from {
			if slices.Contains(codes, definition.Code) {
				out[definition.Code] = definition
			}
		}
	}

	pick(catalog)
	isKnown := func(code string) bool { _, ok := out[code]; return ok }
	if !slices.ContainsFunc(codes, func(code string) bool { return !isKnown(code) }) {
		return out, nil
	}
	world, err := s.loadWorld(ctx)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	pick(definitions(world))
	return out, nil
}

// OwnArt splits the code of a frame, cover or picture of our own into its kind
// and the challenge that gives it.
func OwnArt(code string) (kind, challenge string, ok bool) {
	rest, ok := strings.CutPrefix(code, "own-")
	if !ok {
		return "", "", false
	}
	return strings.Cut(rest, "-")
}
