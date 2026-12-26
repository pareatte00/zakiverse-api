package userprofile

import (
	"context"

	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/core/pagination"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	userpullhistoryrepo "github.com/zakiverse/zakiverse-api/src/repository/user_pull_history"
	"github.com/zakiverse/zakiverse-api/util/trace"
)

const recentPullLimit = 10

type Completion struct {
	Owned   int64
	Total   int64
	Percent float64
}

type ShowcaseCard struct {
	Card  modelx.Card
	Level int32
}

type Stats struct {
	TotalCards       int64
	TotalPulls       int64
	Completion       map[string]Completion
	HighestLevelCard *ShowcaseCard
	LoginStreak      int32
}

type Detail struct {
	Profile       modelx.UserProfile
	ShowcaseCards []ShowcaseCard
	Stats         Stats
	RecentPulls   []userpullhistoryrepo.Detail
}

func (s *Service) FindOneByUserId(ctx context.Context, userID uuid.UUID) (Detail, code.I) {
	profile, found, err := s.repository.UserProfile.FindOneByUserId(ctx, userID)
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return Detail{}, code.ModelNotFound.Err()
	}
	return s.detail(ctx, profile)
}

// FindOneByIdentifier finds a profile by account id or, failing that, by display
// name — a display name may itself look like an id.
func (s *Service) FindOneByIdentifier(ctx context.Context, identifier string) (Detail, code.I) {
	if userID, err := uuid.Parse(identifier); err == nil {
		detail, codeErr := s.FindOneByUserId(ctx, userID)
		if codeErr.Code() != code.ModelNotFound {
			return detail, codeErr
		}
	}

	profile, found, err := s.repository.UserProfile.FindOneByDisplayName(ctx, identifier)
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	if !found {
		return Detail{}, code.ModelNotFound.Err()
	}
	return s.detail(ctx, profile)
}

func (s *Service) detail(ctx context.Context, profile modelx.UserProfile) (Detail, code.I) {
	stats, err := s.stats(ctx, profile.UserID)
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	showcase, err := s.showcase(ctx, profile)
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	recent, err := s.repository.UserPullHistory.FindAll(ctx, userpullhistoryrepo.FindAllParam{
		Pagination: pagination.New().SetPageSize(recentPullLimit),
		UserID:     &profile.UserID,
	})
	if err != nil {
		return Detail{}, code.HttpInternalServerError.Err().WithError(trace.Wrap(err))
	}
	return Detail{Profile: profile, ShowcaseCards: showcase, Stats: stats, RecentPulls: recent.Data}, code.OK()
}

// showcase resolves the chosen cards in order, dropping any no longer owned.
func (s *Service) showcase(ctx context.Context, profile modelx.UserProfile) ([]ShowcaseCard, error) {
	ids := profile.ShowcaseCardIDs()
	levels, err := s.repository.UserCard.FindLevels(ctx, profile.UserID, ids)
	if err != nil {
		return nil, err
	}
	cards, err := s.repository.Card.FindAllByIds(ctx, ids)
	if err != nil {
		return nil, err
	}

	byID := make(map[uuid.UUID]modelx.Card, len(cards))
	for _, card := range cards {
		byID[card.ID] = card
	}

	out := make([]ShowcaseCard, 0, len(ids))
	for _, id := range ids {
		if level, owned := levels[id]; owned {
			out = append(out, ShowcaseCard{Card: byID[id], Level: level})
		}
	}
	return out, nil
}

func (s *Service) stats(ctx context.Context, userID uuid.UUID) (Stats, error) {
	users := []uuid.UUID{userID}
	cards, err := s.repository.UserCard.CountByUsers(ctx, users)
	if err != nil {
		return Stats{}, err
	}
	pulls, err := s.repository.UserPullHistory.CountByUsers(ctx, users)
	if err != nil {
		return Stats{}, err
	}
	streaks, err := s.repository.UserCheckIn.FindMaxStreaks(ctx, users)
	if err != nil {
		return Stats{}, err
	}
	completion, err := s.repository.UserCard.FindCompletion(ctx, userID)
	if err != nil {
		return Stats{}, err
	}
	highest, found, err := s.repository.UserCard.FindHighestLevel(ctx, userID)
	if err != nil {
		return Stats{}, err
	}

	stats := Stats{
		TotalCards:  cards[userID],
		TotalPulls:  pulls[userID],
		LoginStreak: streaks[userID],
		Completion:  make(map[string]Completion, len(completion)),
	}
	for _, c := range completion {
		stats.Completion[c.Rarity] = Completion{Owned: c.Owned, Total: c.Total, Percent: percent(c.Owned, c.Total)}
	}
	if found {
		stats.HighestLevelCard = &ShowcaseCard{Card: highest.Card, Level: highest.Level}
	}
	return stats, nil
}

// percent is cut, not rounded, to one decimal so 100 means complete.
func percent(owned, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(owned*1000/total) / 10
}
