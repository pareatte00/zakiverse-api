package packpool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	packpoolservice "github.com/zakiverse/zakiverse-api/src/service/pack_pool"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type findAllQuery struct {
	model.PaginationQuery

	Search     *string `form:"search" validate:"omitempty,max=100"`
	BannerType *string `form:"banner_type" validate:"omitempty,oneof=standard featured"`
	IsActive   *bool   `form:"is_active"`
}

// @Pagination
// @Response 200
type findAllResponse []model.PackPoolResponse

// @Summary List pack pools
// @Tag Admin / Pack pool
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.PackPool.FindAll(c.Request.Context(), packpoolservice.FindAllParam{
		Pagination: query.Pagination(),
		Search:     query.Search,
		BannerType: query.BannerType,
		IsActive:   query.IsActive,
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllResponse(model.PackPoolResponse{}.ListModel(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}
