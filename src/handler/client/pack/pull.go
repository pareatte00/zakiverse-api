package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
	code.PackNotActive,
	code.BannerNotActive,
	code.PackNotInRotation,
	code.InsufficientCoins,
}

// @Uri
type pullUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type pullRequest struct {
	// How many packs to open in a row, each of cards_per_pull cards.
	Packs int32 `json:"packs" validate:"required,oneof=1 10"`
}

type pullResponseBalance struct {
	Coin       int32 `json:"coin"`
	CoinSpent  int32 `json:"coin_spent"`
	CoinGained int32 `json:"coin_gained"`
}

// @Response 200
type pullResponse struct {
	Cards   []model.PulledCardResponse `json:"cards"`
	Balance pullResponseBalance        `json:"balance"`
}

// @Summary Pull a pack
// @Description Costs coins for every card. A failed pull costs nothing.
func (h Handler) Pull(c *gin.Context) {
	var uri pullUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request pullRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	payload, codeErr := h.service.Pack.Pull(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uuid.MustParse(uri.ID), request.Packs)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(pullResponse{
		Cards: model.PulledCardResponse{}.ListService(payload.Cards),
		Balance: pullResponseBalance{
			Coin:       payload.Coin,
			CoinSpent:  payload.CoinSpent,
			CoinGained: payload.CoinGained,
		},
	}))
}
