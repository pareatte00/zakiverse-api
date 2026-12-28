package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	admincard "github.com/zakiverse/zakiverse-api/src/handler/admin/card"
	clientcard "github.com/zakiverse/zakiverse-api/src/handler/client/card"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type CardDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Card(router *gin.RouterGroup, d CardDependency) {
	clientHandler := clientcard.New(clientcard.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("card", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
		auth.GET("prize", clientHandler.FindPrizes)
		auth.POST("prize/claim", clientHandler.ClaimPrizes)
		auth.GET(":id", clientHandler.FindOneById)
	}

	adminHandler := admincard.New(admincard.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/card", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission, d.Middleware.RecordChange)
	{
		admin.POST("", adminHandler.CreateOne)
		admin.GET("", adminHandler.FindAll)
		admin.GET(":id", adminHandler.FindOneById)
		admin.PUT(":id", adminHandler.UpdateOne)
		admin.DELETE(":id", adminHandler.DeleteOne)
	}
}
