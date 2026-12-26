package checkinplan

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	checkinplanservice "github.com/zakiverse/zakiverse-api/src/service/check_in_plan"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type findAllQuery struct {
	model.PaginationQuery

	Search   *string `form:"search" validate:"omitempty,max=100"`
	IsActive *bool   `form:"is_active"`
}

// @Pagination
// @Response 200
type findAllResponse []model.CheckInPlanResponse

// @Summary List check-in plans
// @Tag Admin / Check-in plan
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.CheckInPlan.FindAll(c.Request.Context(), checkinplanservice.FindAllParam{
		Pagination: query.Pagination(),
		Search:     query.Search,
		IsActive:   query.IsActive,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllResponse(model.CheckInPlanResponse{}.ListModel(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}
