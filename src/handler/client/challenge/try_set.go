package challenge

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
	code.CombineWrongSize,
	code.CombineCardNotOwned,
	code.CombineEventCard,
}

// @Uri
type trySetUri struct {
	Code string `uri:"code" validate:"required,max=64"`
}

// @Request
type trySetRequest struct {
	// Exactly as many owned cards as the set takes.
	CardIDs []uuid.UUID `json:"card_ids" validate:"required,max=20,dive,gouuid"`
}

// @Response 200
type trySetResponse struct {
	IsSolved bool `json:"is_solved"`
	// How many of the chosen cards belong to the set.
	Belong int `json:"belong"`
}

// @Summary Combine cards to solve a set
// @Description A wrong try costs nothing and says how many cards belong. No card is used up.
func (h Handler) TrySet(c *gin.Context) {
	var uri trySetUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}
	var request trySetRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	payload, codeErr := h.service.Challenge.TrySet(c.Request.Context(), corecontext.MustGetAuthenticated(c).ID, uri.Code, request.CardIDs)
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(trySetResponse{IsSolved: payload.IsSolved, Belong: payload.Belong}))
}
