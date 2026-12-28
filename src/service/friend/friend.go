package friend

import (
	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
	"github.com/zakiverse/zakiverse-api/src/repository"
	userprofile "github.com/zakiverse/zakiverse-api/src/service/user_profile"
)

type Dependency struct {
	Repository  *repository.Repository
	UserProfile *userprofile.Service
}

type Service struct {
	repository  *repository.Repository
	userProfile *userprofile.Service
}

func New(d Dependency) *Service {
	return &Service{repository: d.Repository, userProfile: d.UserProfile}
}

// Status is what another player is to the one who looks.
type Status string

const (
	StatusNone   Status = "none"
	StatusFriend Status = "friend"
	// StatusSent waits for the other player's answer.
	StatusSent Status = "sent"
	// StatusAsked waits for an answer to the other player.
	StatusAsked Status = "asked"
)

type Player struct {
	userprofile.Look

	Status Status
}

func statusOf(friendship modelx.Friendship, userID uuid.UUID) Status {
	switch {
	case friendship.AcceptedAt != nil:
		return StatusFriend
	case friendship.RequesterID == userID:
		return StatusSent
	default:
		return StatusAsked
	}
}
