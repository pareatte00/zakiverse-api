package model

import (
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

type AccountResponse struct {
	ID        uuid.UUID `json:"id"`
	DiscordID *string   `json:"discord_id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Avatar    *string   `json:"avatar"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (r AccountResponse) FromModel(account modelx.Account) AccountResponse {
	return AccountResponse{
		ID:        account.ID,
		DiscordID: account.DiscordID,
		Username:  account.Username,
		Email:     account.Email,
		Avatar:    account.Avatar,
		Role:      account.Role,
		CreatedAt: account.CreatedAt,
		UpdatedAt: account.UpdatedAt,
	}
}

func (r AccountResponse) ListModel(ds []modelx.Account) []AccountResponse {
	out := make([]AccountResponse, len(ds))
	for i, d := range ds {
		out[i] = AccountResponse{}.FromModel(d)
	}
	return out
}
