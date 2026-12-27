package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	adminpack "github.com/zakiverse/zakiverse-api/src/handler/admin/pack"
	clientpack "github.com/zakiverse/zakiverse-api/src/handler/client/pack"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type PackDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Pack(router *gin.RouterGroup, d PackDependency) {
	clientHandler := clientpack.New(clientpack.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("pack", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
		auth.GET(":id", clientHandler.FindOneById)
		auth.GET(":id/pity", clientHandler.FindPity)
		auth.GET(":id/history", clientHandler.FindPullHistory)
		auth.POST(":id/pull", clientHandler.Pull)
	}

	adminHandler := adminpack.New(adminpack.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/pack", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission, d.Middleware.RecordChange)
	{
		admin.POST("", adminHandler.CreateOne)
		admin.POST("from-anime", adminHandler.CreateFromAnime)
		admin.GET("", adminHandler.FindAll)
		admin.GET(":id", adminHandler.FindOneById)
		admin.PUT(":id", adminHandler.UpdateOne)
		admin.DELETE(":id", adminHandler.DeleteOne)
		admin.POST(":id/cards", adminHandler.AddCards)
		admin.DELETE(":id/cards", adminHandler.RemoveCards)
	}
}
