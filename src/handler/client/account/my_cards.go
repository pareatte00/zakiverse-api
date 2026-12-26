package account

import (
	"net/http"

	"github.com/gin-gonic/gin"
	corecontext "github.com/zakiverse/zakiverse-api/core/context"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	usercardservice "github.com/zakiverse/zakiverse-api/src/service/user_card"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type myCardsQuery struct {
	model.PaginationQuery
}

// @Pagination
// @Response 200
type myCardsResponse []model.UserCardResponse

// @Summary List my cards
func (h Handler) MyCards(c *gin.Context) {
	var query myCardsQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	userID := corecontext.MustGetAuthenticated(c).ID
	payload, codeErr := h.service.UserCard.FindAll(c.Request.Context(), usercardservice.FindAllParam{
		Pagination: query.Pagination(),
		UserID:     &userID,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(myCardsResponse(model.UserCardResponse{}.ListModel(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}
