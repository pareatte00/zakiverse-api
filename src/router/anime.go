package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	adminanime "github.com/zakiverse/zakiverse-api/src/handler/admin/anime"
	clientanime "github.com/zakiverse/zakiverse-api/src/handler/client/anime"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type AnimeDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Anime(router *gin.RouterGroup, d AnimeDependency) {
	clientHandler := clientanime.New(clientanime.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("anime", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
		auth.GET(":id", clientHandler.FindOneById)
	}

	adminHandler := adminanime.New(adminanime.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/anime", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission, d.Middleware.RecordChange)
	{
		admin.POST("", adminHandler.CreateOne)
		admin.GET("", adminHandler.FindAll)
		admin.GET(":id", adminHandler.FindOneById)
		admin.PUT(":id", adminHandler.UpdateOne)
		admin.DELETE(":id", adminHandler.DeleteOne)
	}
}
