package pack

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	packservice "github.com/zakiverse/zakiverse-api/src/service/pack"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type findAllQuery struct {
	model.PaginationQuery

	Search *string `form:"search" validate:"omitempty,max=100"`
	// true lists only packs in no pool, false only packs in one.
	Unassigned *bool   `form:"unassigned"`
	PoolID     *string `form:"pool_id" validate:"omitempty,uuid"`
}

// @Pagination
// @Response 200
type findAllResponse []model.PackSummaryResponse

// @Summary List packs
// @Tag Admin / Pack
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.Pack.FindAll(c.Request.Context(), packservice.FindAllParam{
		Pagination: query.Pagination(),
		Search:     query.Search,
		Unassigned: query.Unassigned,
		PoolID:     binder.UUIDPtr(query.PoolID),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllResponse(model.PackSummaryResponse{}.ListModel(payload.Data, h.config.Game))).
		WithMeta(payload.Pagination.Response()))
}
