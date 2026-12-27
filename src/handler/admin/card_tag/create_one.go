package cardtag

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
	jetmodel "github.com/zakiverse/zakiverse-api/database/zakiverse-db/public/model"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	cardtagservice "github.com/zakiverse/zakiverse-api/src/service/card_tag"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @ErrorCode
var _ = []code.Code{
	code.DbConstraintUnique,
}

// @Request
type createOneRequest struct {
	Name string `json:"name" validate:"required,max=50"`
	// Gives every card with this tag the event's look.
	Event *string `json:"event" validate:"omitempty,oneof=new_year chinese_new_year valentine songkran halloween loy_krathong christmas"`
}

// @Response 201
type createOneResponse struct {
	model.CardTagResponse
}

// @Summary Create a card tag
// @Description The name is trimmed and lower-cased. An event gives every card with this tag its effects; a character can have a normal card and an event card by using two tags.
// @Tag Admin / Card tag
func (h Handler) CreateOne(c *gin.Context) {
	var request createOneRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	created, codeErr := h.service.CardTag.CreateOne(c.Request.Context(), cardtagservice.CreateOneParam{
		Name:  request.Name,
		Event: (*jetmodel.CardEvent)(request.Event),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(createOneResponse{}.FromModel(created)))
}
