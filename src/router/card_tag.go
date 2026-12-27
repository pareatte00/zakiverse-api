package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	admincardtag "github.com/zakiverse/zakiverse-api/src/handler/admin/card_tag"
	clientcardtag "github.com/zakiverse/zakiverse-api/src/handler/client/card_tag"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type CardTagDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func CardTag(router *gin.RouterGroup, d CardTagDependency) {
	clientHandler := clientcardtag.New(clientcardtag.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("card-tag", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
	}

	adminHandler := admincardtag.New(admincardtag.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	admin := router.Group("admin/card-tag", d.Middleware.AuthFirebase, d.Middleware.EnforcePermission, d.Middleware.RecordChange)
	{
		admin.POST("", adminHandler.CreateOne)
		admin.GET("", adminHandler.FindAll)
		admin.GET(":id", adminHandler.FindOneById)
		admin.PUT(":id", adminHandler.UpdateOne)
		admin.DELETE(":id", adminHandler.DeleteOne)
	}
}
