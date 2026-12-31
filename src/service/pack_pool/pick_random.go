package packpool

import (
	"slices"
	"time"

	"github.com/google/uuid"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	"github.com/zakiverse/zakiverse-api/util/random"
)

type randomPick struct {
	ids []uuid.UUID
	// lastOfRound are picks too: the last ones that still had their turn to come
	// when the others already start a new round.
	lastOfRound []uuid.UUID
	startsRound bool
}

// pickRandom picks count packs by chance for a pool. In a round every pack has its
// turn before one returns, and the packs offered now only stay when there are too
// few others. packs are all of the pool's, the ones offered now first; those
// without cards cannot be opened, so they are left out.
func pickRandom(packs []packrepo.WithCardCount, count int, roundStartedAt *time.Time) randomPick {
	type candidate struct {
		id            uuid.UUID
		isNow, hadOne bool
	}
	var candidates []candidate
	for i, pack := range packs {
		if pack.TotalCards == 0 {
			continue
		}
		isNow := i < count && roundStartedAt != nil
		at := pack.LastPoolActivatedAt
		candidates = append(candidates, candidate{
			id:     pack.ID,
			isNow:  isNow,
			hadOne: roundStartedAt != nil && (at == nil && isNow || at != nil && !at.Before(*roundStartedAt)),
		})
	}

	random.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
	rank := func(c candidate) int {
		switch {
		case c.isNow:
			return 2
		case c.hadOne:
			return 1
		}
		return 0
	}
	slices.SortStableFunc(candidates, func(a, b candidate) int { return rank(a) - rank(b) })

	picks := candidates[:min(count, len(candidates))]
	hadOne := func(c candidate) bool { return c.hadOne }
	isWaiting := func(c candidate) bool { return !c.hadOne }
	repeats := slices.ContainsFunc(picks, hadOne)

	out := randomPick{startsRound: len(picks) > 0 && (roundStartedAt == nil || repeats && !slices.ContainsFunc(candidates[len(picks):], isWaiting))}
	for _, pick := range picks {
		if out.startsRound && repeats && !pick.hadOne {
			out.lastOfRound = append(out.lastOfRound, pick.id)
			continue
		}
		out.ids = append(out.ids, pick.id)
	}
	return out
}
