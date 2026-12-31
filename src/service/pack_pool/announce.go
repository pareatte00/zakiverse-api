package packpool

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/logger"
	"github.com/zakiverse/zakiverse-api/src/repository"
	inboxmessagerepo "github.com/zakiverse/zakiverse-api/src/repository/inbox_message"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	"github.com/zakiverse/zakiverse-api/src/service/push"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// announce tells everybody about the packs that opened since the last run. The
// phone hears of all of them. Only the ones worth an intro get a message, which
// is what plays it.
func (s *Service) announce(ctx context.Context, now time.Time) error {
	open, err := s.findOpen(ctx)
	if err != nil {
		return trace.Wrap(err)
	}

	openIDs := make([]uuid.UUID, len(open))
	for i, pack := range open {
		openIDs[i] = pack.ID
	}

	var opened int
	err = s.repository.TxFunc(ctx, func(txRepo *repository.Repository) error {
		if err := txRepo.Pack.ClearAnnounced(ctx, openIDs); err != nil {
			return trace.Wrap(err)
		}
		announced, err := txRepo.Pack.Announce(ctx, openIDs, now)
		if err != nil {
			return trace.Wrap(err)
		}
		opened = len(announced)

		ids := make([]uuid.UUID, len(announced))
		for i, pack := range announced {
			ids[i] = pack.ID
		}
		packs := withIntro(open, ids)
		if len(packs) == 0 {
			return nil
		}

		ids = ids[:0]
		for _, pack := range packs {
			ids = append(ids, pack.ID)
		}
		packIDs, err := json.Marshal(ids)
		if err != nil {
			return trace.Wrap(err)
		}
		title, body := newPacksText(packs)
		_, err = txRepo.InboxMessage.CreateOne(ctx, inboxmessagerepo.CreateOneParam{Title: title, Body: body, PackIDs: string(packIDs)})
		return trace.Wrap(err)
	})
	if err != nil || opened == 0 {
		return trace.Wrap(err)
	}

	logger.Info("New packs announced", logger.Field("packs", opened))
	s.push.Notify(nil, newPacksPush(opened))
	return nil
}

// withIntro returns the announced packs that players have never seen, and the
// ones of an event. The others are only back, and turn over on Home.
func withIntro(open []packrepo.WithCardCount, announced []uuid.UUID) (packs []packrepo.WithCardCount) {
	for _, pack := range open {
		if slices.Contains(announced, pack.ID) && (pack.FirstAnnouncedAt == nil || pack.IsEvent()) {
			packs = append(packs, pack)
		}
	}
	return packs
}

// findOpen returns the packs players can open now. One without cards is not
// ready, so it is announced once it has some.
func (s *Service) findOpen(ctx context.Context) (open []packrepo.WithCardCount, err error) {
	pools, err := s.repository.PackPool.FindAllActive(ctx)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	for _, pool := range pools {
		packs, err := s.repository.Pack.FindAllCurrentByPool(ctx, pool.ID, pool.ActiveCount)
		if err != nil {
			return nil, trace.Wrap(err)
		}
		for _, pack := range packs {
			if pack.TotalCards > 0 {
				open = append(open, pack)
			}
		}
	}
	return open, nil
}

func newPacksText(packs []packrepo.WithCardCount) (title, body string) {
	if len(packs) == 1 {
		return "New pack", packs[0].Name + " is open now"
	}
	if len(packs) == 2 {
		return "New packs", fmt.Sprintf("%s and %s are open now", packs[0].Name, packs[1].Name)
	}
	if len(packs) == 3 {
		return "New packs", fmt.Sprintf("%s, %s and %s are open now", packs[0].Name, packs[1].Name, packs[2].Name)
	}
	return "New packs", fmt.Sprintf("%s and %d more are open now", packs[0].Name, len(packs)-1)
}

// newPacksPush is the notification on the phone. It keeps the names and the art
// for the intro in the game, or there would be nothing left to reveal.
func newPacksPush(count int) push.Message {
	message := push.Message{Title: "New pack", Body: "A new pack is open. Come see which one!", URL: "/", Tag: "new-packs"}
	if count > 1 {
		message.Title = "New packs"
		message.Body = fmt.Sprintf("%d new packs are open. Come see which ones!", count)
	}
	return message
}
