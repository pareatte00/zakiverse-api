package model

import (
	"time"

	"github.com/google/uuid"
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

type AccountResponse struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	// False while the name is one we made up, for the website to ask for one.
	IsNameChosen bool      `json:"is_name_chosen"`
	Email        string    `json:"email"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (r AccountResponse) FromModel(account modelx.Account) AccountResponse {
	return AccountResponse{
		ID:           account.ID,
		Username:     account.Username,
		IsNameChosen: account.IsNameChosen,
		Email:        account.Email,
		Role:         account.Role,
		CreatedAt:    account.CreatedAt,
		UpdatedAt:    account.UpdatedAt,
	}
}

func (r AccountResponse) ListModel(ds []modelx.Account) []AccountResponse {
	out := make([]AccountResponse, len(ds))
	for i, d := range ds {
		out[i] = AccountResponse{}.FromModel(d)
	}
	return out
}
