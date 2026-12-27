package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	adminchange "github.com/zakiverse/zakiverse-api/src/handler/admin/change"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type ChangeDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Change(router *gin.RouterGroup, d ChangeDependency) {
	adminHandler := adminchange.New(adminchange.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/change", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission)
	{
		admin.GET("", adminHandler.FindAll)
		admin.GET(":id", adminHandler.FindOneById)
	}
}
