package packpool

import (
	"context"
	"time"

	"github.com/zakiverse/zakiverse-api/logger"
	inboxmessagerepo "github.com/zakiverse/zakiverse-api/src/repository/inbox_message"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const (
	releaseGiftTitle = "Release day gift"
	releaseGiftCoin  = 500
)

// firstReleaseGift is the first release day with a gift.
var firstReleaseGift = time.Date(2027, time.January, 1, 0, 0, 0, 0, gameday.Zone)

// sendReleaseGift gives everybody coins on the 1st and the 15th, the days new
// packs come out. When nobody was there on the day, it is sent as soon as
// somebody is. What was sent is what keeps it from going out twice.
func (s *Service) sendReleaseGift(ctx context.Context, now time.Time) error {
	day := releaseDay(now)
	if day.Before(firstReleaseGift) {
		return nil
	}
	isSent, err := s.repository.InboxMessage.ExistsSince(ctx, releaseGiftTitle, day)
	if err != nil || isSent {
		return trace.Wrap(err)
	}

	_, err = s.repository.InboxMessage.CreateOne(ctx, inboxmessagerepo.CreateOneParam{
		Title:   releaseGiftTitle,
		Body:    "New packs come out on the 1st and the 15th. Here are some coins to open them.",
		Coin:    releaseGiftCoin,
		PackIDs: "[]",
	})
	if err != nil {
		return trace.Wrap(err)
	}
	logger.Info("Release gift sent", logger.Field("day", day.Format(time.DateOnly)))
	return nil
}

// releaseDay is when the latest release day began, in the zone of the game.
func releaseDay(now time.Time) time.Time {
	year, month, day := now.In(gameday.Zone).Date()
	if day < 15 {
		return time.Date(year, month, 1, 0, 0, 0, 0, gameday.Zone)
	}
	return time.Date(year, month, 15, 0, 0, 0, 0, gameday.Zone)
}
