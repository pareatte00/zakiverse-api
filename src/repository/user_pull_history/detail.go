package userpullhistory

import (
	modelx "github.com/zakiverse/zakiverse-api/database/model"
)

// Detail is a pull with the card it gave.
type Detail struct {
	modelx.UserPullHistory

	Card    modelx.Card
	CardTag modelx.CardTag
	Anime   modelx.Anime
}
