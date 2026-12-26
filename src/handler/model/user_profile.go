package model

import (
	"time"

	"github.com/google/uuid"
	userprofileservice "github.com/zakiverse/zakiverse-api/src/service/user_profile"
)

type ProfileCardResponse struct {
	CardID uuid.UUID `json:"card_id"`
	Name   string    `json:"name"`
	Image  string    `json:"image"`
	Rarity string    `json:"rarity"`
	Level  int32     `json:"level"`
}

func (r ProfileCardResponse) FromService(card userprofileservice.ShowcaseCard) ProfileCardResponse {
	return ProfileCardResponse{
		CardID: card.Card.ID,
		Name:   card.Card.Name,
		Image:  card.Card.Image,
		Rarity: card.Card.Rarity.String(),
		Level:  card.Level,
	}
}

type ProfileCompletionResponse struct {
	Owned   int64   `json:"owned"`
	Total   int64   `json:"total"`
	Percent float64 `json:"percent"`
}

type ProfileStatsResponse struct {
	TotalCards int64 `json:"total_cards"`
	TotalPulls int64 `json:"total_pulls"`
	// Keyed by rarity.
	Completion       map[string]ProfileCompletionResponse `json:"completion"`
	HighestLevelCard *ProfileCardResponse                 `json:"highest_level_card"`
	LoginStreak      int32                                `json:"login_streak"`
}

type ProfileRecentPullResponse struct {
	CardID   uuid.UUID `json:"card_id"`
	Name     string    `json:"name"`
	Image    string    `json:"image"`
	Rarity   string    `json:"rarity"`
	PulledAt time.Time `json:"pulled_at"`
	WasNew   bool      `json:"was_new"`
}

type UserProfileResponse struct {
	AccountID     uuid.UUID                   `json:"account_id"`
	DisplayName   string                      `json:"display_name"`
	Bio           string                      `json:"bio"`
	ShowcaseCards []ProfileCardResponse       `json:"showcase_cards"`
	Stats         ProfileStatsResponse        `json:"stats"`
	RecentPulls   []ProfileRecentPullResponse `json:"recent_pulls"`
}

func (r UserProfileResponse) FromService(profile userprofileservice.Detail) UserProfileResponse {
	stats := ProfileStatsResponse{
		TotalCards:  profile.Stats.TotalCards,
		TotalPulls:  profile.Stats.TotalPulls,
		LoginStreak: profile.Stats.LoginStreak,
		Completion:  make(map[string]ProfileCompletionResponse, len(profile.Stats.Completion)),
	}
	for rarity, c := range profile.Stats.Completion {
		stats.Completion[rarity] = ProfileCompletionResponse{Owned: c.Owned, Total: c.Total, Percent: c.Percent}
	}
	if highest := profile.Stats.HighestLevelCard; highest != nil {
		card := ProfileCardResponse{}.FromService(*highest)
		stats.HighestLevelCard = &card
	}

	showcase := make([]ProfileCardResponse, len(profile.ShowcaseCards))
	for i, card := range profile.ShowcaseCards {
		showcase[i] = ProfileCardResponse{}.FromService(card)
	}

	pulls := make([]ProfileRecentPullResponse, len(profile.RecentPulls))
	for i, pull := range profile.RecentPulls {
		pulls[i] = ProfileRecentPullResponse{
			CardID:   pull.CardID,
			Name:     pull.Card.Name,
			Image:    pull.Card.Image,
			Rarity:   pull.Rarity.String(),
			PulledAt: pull.PulledAt,
			WasNew:   pull.IsNew,
		}
	}

	return UserProfileResponse{
		AccountID:     profile.Profile.UserID,
		DisplayName:   profile.Profile.DisplayName,
		Bio:           profile.Profile.Bio,
		ShowcaseCards: showcase,
		Stats:         stats,
		RecentPulls:   pulls,
	}
}

type UserProfileSummaryResponse struct {
	AccountID   uuid.UUID `json:"account_id"`
	DisplayName string    `json:"display_name"`
	TotalCards  int64     `json:"total_cards"`
	LoginStreak int32     `json:"login_streak"`
}

func (r UserProfileSummaryResponse) ListService(ds []userprofileservice.Summary) []UserProfileSummaryResponse {
	out := make([]UserProfileSummaryResponse, len(ds))
	for i, d := range ds {
		out[i] = UserProfileSummaryResponse{
			AccountID:   d.Profile.UserID,
			DisplayName: d.Profile.DisplayName,
			TotalCards:  d.TotalCards,
			LoginStreak: d.LoginStreak,
		}
	}
	return out
}
