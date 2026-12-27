package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	adminusercard "github.com/zakiverse/zakiverse-api/src/handler/admin/user_card"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type UserCardDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func UserCard(router *gin.RouterGroup, d UserCardDependency) {
	adminHandler := adminusercard.New(adminusercard.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/account", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission, d.Middleware.RecordChange)
	{
		admin.POST(":id/card", adminHandler.CreateOne)
		admin.DELETE(":id/card/:card_id", adminHandler.DeleteOne)
	}
}
