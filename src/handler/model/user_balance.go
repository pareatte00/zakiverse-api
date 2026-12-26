package model

import (
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

type UserBalanceResponse struct {
	Coin int32 `json:"coin"`
}

func (r UserBalanceResponse) FromModel(balance modelx.UserBalance) UserBalanceResponse {
	return UserBalanceResponse{Coin: balance.Coin}
}
