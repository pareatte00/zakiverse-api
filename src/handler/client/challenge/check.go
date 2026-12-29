package challenge

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Request
type checkRequest struct {
	// Challenges that only the website can see, done just now.
	Codes []string `json:"codes" validate:"omitempty,max=100,dive,max=64"`
}

// @Response 200
type checkResponse struct {
	// What is done since the last check.
	Earned []model.ChallengeResponse `json:"earned"`
	// How many rewards wait.
	Claimable int `json:"claimable"`
	// How many cards at the top level have a prize that waits.
	CardPrizes int `json:"card_prizes"`
	// How many sets the player has every card of and did not solve.
	ReadySets int `json:"ready_sets"`
}

// @Summary Check for challenges that are done
// @Description Also counts today as a day the player came by.
func (h Handler) Check(c *gin.Context) {
	var request checkRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	payload, codeErr := h.service.Challenge.Check(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, request.Codes)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(checkResponse{
		Earned:     model.ChallengeResponse{}.ListService(payload.Earned),
		Claimable:  payload.Claimable,
		CardPrizes: payload.CardPrizes,
		ReadySets:  payload.ReadySets,
	}))
}
