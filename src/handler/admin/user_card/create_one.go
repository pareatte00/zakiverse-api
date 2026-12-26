package usercard

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	usercardservice "github.com/zakiverse/zakiverse-api/src/service/user_card"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.AccountCardAlreadyOwned,
	code.DbConstraintForeignKey,
}

// @Uri
type createOneUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type createOneRequest struct {
	CardID string `json:"card_id" validate:"required,uuid"`
}

// @Response 201
type createOneResponse struct {
	model.UserCardResponse
}

// @Summary Give an account a card
// @Tag Admin / User card
func (h Handler) CreateOne(c *gin.Context) {
	var uri createOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request createOneRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	created, codeErr := h.service.UserCard.CreateOne(c.Request.Context(), usercardservice.CreateOneParam{
		UserID: uuid.MustParse(uri.ID),
		CardID: uuid.MustParse(request.CardID),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(createOneResponse{}.FromModel(created)))
}
