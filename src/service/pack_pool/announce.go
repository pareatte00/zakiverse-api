package packpool

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/logger"
	"github.com/zakiverse/zakiverse-api/src/repository"
	inboxmessagerepo "github.com/zakiverse/zakiverse-api/src/repository/inbox_message"
	"github.com/zakiverse/zakiverse-api/src/service/push"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

// announce tells everybody about the packs that opened since the last run, in
// one message. A pack counts as new again when it returns.
func (s *Service) announce(ctx context.Context, now time.Time) error {
	openIDs, err := s.findOpenIDs(ctx)
	if err != nil {
		return trace.Wrap(err)
	}

	var packs []modelx.Pack
	err = s.repository.TxFunc(ctx, func(txRepo *repository.Repository) error {
		if err := txRepo.Pack.ClearAnnounced(ctx, openIDs); err != nil {
			return trace.Wrap(err)
		}
		packs, err = txRepo.Pack.Announce(ctx, openIDs, now)
		if err != nil || len(packs) == 0 {
			return trace.Wrap(err)
		}

		ids := make([]uuid.UUID, len(packs))
		for i, pack := range packs {
			ids[i] = pack.ID
		}
		packIDs, err := json.Marshal(ids)
		if err != nil {
			return trace.Wrap(err)
		}
		title, body := newPacksText(packs)
		_, err = txRepo.InboxMessage.CreateOne(ctx, inboxmessagerepo.CreateOneParam{Title: title, Body: body, PackIDs: string(packIDs)})
		return trace.Wrap(err)
	})
	if err != nil || len(packs) == 0 {
		return trace.Wrap(err)
	}

	logger.Info("New packs announced", logger.Field("packs", len(packs)))
	s.push.Notify(nil, newPacksPush(len(packs)))
	return nil
}

// findOpenIDs returns the packs players can open now. One without cards is not
// ready, so it is announced once it has some.
func (s *Service) findOpenIDs(ctx context.Context) (ids []uuid.UUID, err error) {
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
				ids = append(ids, pack.ID)
			}
		}
	}
	return ids, nil
}

func newPacksText(packs []modelx.Pack) (title, body string) {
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
