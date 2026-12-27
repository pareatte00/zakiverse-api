package cardtag

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/zakiverse/zakiverse-api/core/code"
	jetmodel "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	cardtagservice "github.com/zakiverse/zakiverse-api/src/service/card_tag"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.ModelNotFound,
	code.DbConstraintUnique,
}

// @Uri
type updateOneUri struct {
	ID string `uri:"id" validate:"required,uuid"`
}

// @Request
type updateOneRequest struct {
	Name string `json:"name" validate:"omitempty,min=1,max=50"`
	// Gives every card with this tag the event's look. Null removes it.
	Event *string `json:"event" validate:"omitempty,oneof=new_year chinese_new_year valentine songkran halloween loy_krathong christmas"`
}

// @Response 200
type updateOneResponse struct {
	model.CardTagResponse
}

// @Summary Update a card tag
// @Tag Admin / Card tag
func (h Handler) UpdateOne(c *gin.Context) {
	var uri updateOneUri
	if !binder.ShouldBindUri(c, &uri) {
		return
	}

	var request updateOneRequest
	if !binder.ShouldBindBufferedJson(c, &request) {
		return
	}

	updated, codeErr := h.service.CardTag.UpdateOne(c.Request.Context(), uuid.MustParse(uri.ID), cardtagservice.UpdateOneParam{
		Name:  binder.JsonOpt(c, "name", request.Name),
		Event: binder.JsonOpt(c, "event", (*jetmodel.CardEvent)(request.Event)),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().WithPayload(updateOneResponse{}.FromModel(updated)))
}
