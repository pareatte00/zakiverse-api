package cardtag

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/core/code"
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
}

// @Response 201
type createOneResponse struct {
	model.CardTagResponse
}

// @Summary Create a card tag
// @Description The name is trimmed and lower-cased.
// @Tag Admin / Card tag
func (h Handler) CreateOne(c *gin.Context) {
	var request createOneRequest
	if !binder.ShouldBindJson(c, &request) {
		return
	}

	created, codeErr := h.service.CardTag.CreateOne(c.Request.Context(), cardtagservice.CreateOneParam{
		Name: request.Name,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusCreated, response.NewHttp().WithPayload(createOneResponse{}.FromModel(created)))
}
