package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	adminpackpool "github.com/zakiverse/zakiverse-api/src/handler/admin/pack_pool"
	clientpackpool "github.com/zakiverse/zakiverse-api/src/handler/client/pack_pool"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type PackPoolDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func PackPool(router *gin.RouterGroup, d PackPoolDependency) {
	clientHandler := clientpackpool.New(clientpackpool.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("pack-pool", d.Middleware.AuthFirebase)
	{
		auth.GET("active", clientHandler.FindAllActive)
		auth.GET(":id", clientHandler.FindOneById)
		auth.GET(":id/next-packs", clientHandler.FindNextPacks)
	}

	adminHandler := adminpackpool.New(adminpackpool.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/pack-pool", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission, d.Middleware.RecordChange)
	{
		admin.POST("", adminHandler.CreateOne)
		admin.GET("", adminHandler.FindAll)
		admin.PUT("reorder", adminHandler.Reorder)
		admin.GET(":id", adminHandler.FindOneById)
		admin.PUT(":id", adminHandler.UpdateOne)
		admin.DELETE(":id", adminHandler.DeleteOne)
		admin.PUT(":id/packs", adminHandler.AssignPacks)
		admin.PUT(":id/packs/reorder", adminHandler.ReorderPacks)
		admin.PUT(":id/rotation/reorder", adminHandler.ReorderRotation)
	}
}
