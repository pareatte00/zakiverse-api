package challenge

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	cardrepo "github.com/zakiverse/zakiverse-api/src/repository/card"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// keepOpened is how long a change to a card or a set can take to be seen here.
const keepOpened = 5 * time.Minute

// Opened is every pack that players may know about, with its cards. Everybody
// shares it, so it must not be changed.
type Opened struct {
	Packs []modelx.Pack
	Cards []cardrepo.InPack
	sets  []Set
}

// openedCache keeps the cards of the opened packs. They are megabytes, and are
// needed after nearly everything a player does.
type openedCache struct {
	mu       sync.Mutex
	packIDs  []uuid.UUID
	loadedAt time.Time
	cards    []cardrepo.InPack
	sets     []Set
}

func (c *openedCache) isFresh(packIDs []uuid.UUID, now time.Time) bool {
	return !c.loadedAt.IsZero() && now.Sub(c.loadedAt) < keepOpened && slices.Equal(c.packIDs, packIDs)
}

// Opened reads which packs are open every time, so a new one is there at once.
func (s *Service) Opened(ctx context.Context) (Opened, error) {
	packs, err := s.repository.Pack.FindAllInOpenedPools(ctx)
	if err != nil {
		return Opened{}, trace.Wrap(err)
	}
	ids := make([]uuid.UUID, len(packs))
	for i, pack := range packs {
		ids[i] = pack.ID
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })

	s.opened.mu.Lock()
	defer s.opened.mu.Unlock()
	if !s.opened.isFresh(ids, time.Now()) {
		cards, err := s.repository.Card.FindAllByPacks(ctx, ids)
		if err != nil {
			return Opened{}, trace.Wrap(err)
		}
		sets, err := s.loadSets(ctx)
		if err != nil {
			return Opened{}, trace.Wrap(err)
		}
		s.opened.packIDs, s.opened.cards, s.opened.sets, s.opened.loadedAt = ids, cards, sets, time.Now()
	}
	return Opened{Packs: packs, Cards: s.opened.cards, sets: s.opened.sets}, nil
}
