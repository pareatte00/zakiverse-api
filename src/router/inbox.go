package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	admininbox "github.com/zakiverse/zakiverse-api/src/handler/admin/inbox"
	clientinbox "github.com/zakiverse/zakiverse-api/src/handler/client/inbox"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type InboxDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Inbox(router *gin.RouterGroup, d InboxDependency) {
	clientHandler := clientinbox.New(clientinbox.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("inbox", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
		auth.POST("read", clientHandler.Read)
		auth.POST("claim", clientHandler.Claim)
	}

	adminHandler := admininbox.New(admininbox.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/inbox", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission, d.Middleware.RecordChange)
	{
		admin.POST("", adminHandler.CreateOne)
		admin.GET("", adminHandler.FindAll)
		admin.DELETE(":id", adminHandler.DeleteOne)
	}
}
