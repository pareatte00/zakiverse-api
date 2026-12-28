package inbox

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	inboxmessagerepo "github.com/zakiverse/zakiverse-api/src/repository/inbox_message"
	packrepo "github.com/zakiverse/zakiverse-api/src/repository/pack"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const (
	keepDays    = 30
	maxMessages = 50
)

type Message struct {
	inboxmessagerepo.Received

	// Packs that opened and are still open.
	Packs []packrepo.WithCardCount
}

// FindAll returns the news, gifts and new packs for a player, newest first.
func (s *Service) FindAll(ctx context.Context, userID uuid.UUID) ([]Message, code.I) {
	received, err := s.findReceived(ctx, userID, time.Now())
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	ids := []uuid.UUID{}
	for _, message := range received {
		ids = append(ids, packIDsOf(message.InboxMessage)...)
	}
	packs, err := s.findOpenPacks(ctx, ids)
	if err != nil {
		return nil, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	out := make([]Message, 0, len(received))
	for _, message := range received {
		packIDs := packIDsOf(message.InboxMessage)
		item := Message{Received: message}
		for _, id := range packIDs {
			if pack, ok := packs[id]; ok {
				item.Packs = append(item.Packs, pack)
			}
		}
		// All of its packs have closed again.
		if len(packIDs) > 0 && len(item.Packs) == 0 {
			continue
		}
		out = append(out, item)
	}
	return out, code.OK()
}

func (s *Service) findReceived(ctx context.Context, userID uuid.UUID, now time.Time) ([]inboxmessagerepo.Received, error) {
	account, _, err := s.repository.Account.FindOneById(ctx, userID)
	if err != nil {
		return nil, trace.Wrap(err)
	}
	received, err := s.repository.InboxMessage.FindAllByUser(ctx, inboxmessagerepo.FindAllByUserParam{
		UserID:   userID,
		JoinedAt: account.CreatedAt,
		Since:    now.AddDate(0, 0, -keepDays),
		Now:      now,
		Limit:    maxMessages,
	})
	return received, trace.Wrap(err)
}

func (s *Service) findOpenPacks(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]packrepo.WithCardCount, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	packs, err := s.repository.Pack.FindAll(ctx, packrepo.FindAllParam{
		Pagination: pagination.New().SetPageSize(int64(len(ids))),
		IDs:        ids,
	})
	if err != nil {
		return nil, trace.Wrap(err)
	}

	open := make(map[uuid.UUID]packrepo.WithCardCount, len(packs.Data))
	for _, pack := range packs.Data {
		if pack.AnnouncedAt != nil {
			open[pack.ID] = pack
		}
	}
	return open, nil
}
