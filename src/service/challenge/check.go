package challenge

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/util/gameday"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

type CheckPayload struct {
	// Earned are the challenges that are done since the last check.
	Earned []Status
	// Claimable is how many rewards wait.
	Claimable int
	// CardPrizes is how many cards at the top level have a prize that waits.
	CardPrizes int
	// ReadySets is how many sets the player has every card of and did not solve.
	ReadySets int
}

// Check saves what the player has done since the last time: the reported codes,
// which only the website can see, and everything the game can count itself. It
// also notes that the player is here today.
func (s *Service) Check(ctx context.Context, userID uuid.UUID, reported []string) (CheckPayload, code.I) {
	now := time.Now()

	if err := s.repository.UserDay.TouchOne(ctx, userID, gameday.Date(now)); err != nil {
		return CheckPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	var known []string
	for _, reportedCode := range reported {
		if IsReported(reportedCode) {
			known = append(known, reportedCode)
		}
	}
	saved, err := s.repository.UserChallenge.CreateMany(ctx, userID, known)
	if err != nil {
		return CheckPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	isNew := map[string]bool{}
	for _, row := range saved {
		isNew[row.Code] = true
	}

	statuses, earned, err := s.findAllAt(ctx, userID, now)
	if err != nil {
		return CheckPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	var done []string
	for _, status := range statuses {
		if _, isSaved := earned[status.Code]; status.IsEarned && !isSaved {
			done = append(done, status.Code)
		}
	}
	saved, err = s.repository.UserChallenge.CreateMany(ctx, userID, done)
	if err != nil {
		return CheckPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	for _, row := range saved {
		isNew[row.Code] = true
	}

	prizes, err := s.repository.UserCard.FindAllUnclaimed(ctx, userID)
	if err != nil {
		return CheckPayload{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}

	payload := CheckPayload{CardPrizes: len(prizes)}
	for _, status := range statuses {
		if isNew[status.Code] {
			payload.Earned = append(payload.Earned, status)
		}
		if status.IsEarned && !status.IsClaimed {
			payload.Claimable++
		}
		if status.IsReady {
			payload.ReadySets++
		}
	}
	return payload, code.OK()
}
