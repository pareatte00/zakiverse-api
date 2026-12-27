package change

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/src/handler/model"
	adminchangeservice "github.com/zakiverse/zakiverse-api/src/service/admin_change"
	"github.com/zakiverse/zakiverse-api/util/binder"
	"github.com/zakiverse/zakiverse-api/util/response"
)

// @Query
type findAllQuery struct {
	model.PaginationQuery

	Search     *string `form:"search" validate:"omitempty,max=100"` // name of what changed, or the admin's username
	Resource   *string `form:"resource" validate:"omitempty,oneof=account anime card card-tag check-in-plan pack pack-pool"`
	ResourceID *string `form:"resource_id" validate:"omitempty,uuid"`
	AccountID  *string `form:"account_id" validate:"omitempty,uuid"`
}

// @Pagination
// @Response 200
type findAllResponse []model.ChangeResponse

// @Summary List admin changes
// @Description History of what admins created, updated and deleted, newest first. Filter by resource and resource_id for the history of one item.
// @Tag Admin / Change
func (h Handler) FindAll(c *gin.Context) {
	var query findAllQuery
	if !binder.ShouldBindQuery(c, &query) {
		return
	}

	payload, codeErr := h.service.AdminChange.FindAll(c.Request.Context(), adminchangeservice.FindAllParam{
		Pagination: query.Pagination(),
		Search:     query.Search,
		Resource:   query.Resource,
		ResourceID: binder.UUIDPtr(query.ResourceID),
		AccountID:  binder.UUIDPtr(query.AccountID),
	})
	if !codeErr.OK() {
		response.FromCode(c, codeErr)
		return
	}

	response.Http(c, http.StatusOK, response.NewHttp().
		WithPayload(findAllResponse(model.ChangeResponse{}.ListModel(payload.Data))).
		WithMeta(payload.Pagination.Response()))
}
