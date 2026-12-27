package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	admincatalog "github.com/zakiverse/zakiverse-api/src/handler/admin/catalog"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type CatalogDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Catalog(router *gin.RouterGroup, d CatalogDependency) {
	adminHandler := admincatalog.New(admincatalog.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/catalog", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission)
	{
		admin.GET("anime", adminHandler.FindAllAnime)
		admin.GET("anime/:mal_id/pack-plan", adminHandler.PlanPack)
		admin.GET("character", adminHandler.FindAllCharacter)
		admin.GET("character/:mal_id", adminHandler.FindOneCharacter)
	}
}
