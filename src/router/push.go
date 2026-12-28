package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	clientpush "github.com/zakiverse/zakiverse-api/src/handler/client/push"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type PushDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Push(router *gin.RouterGroup, d PushDependency) {
	clientHandler := clientpush.New(clientpush.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("push", d.Middleware.AuthFirebase)
	{
		auth.GET("key", clientHandler.FindKey)
		auth.POST("subscription", clientHandler.Subscribe)
		auth.DELETE("subscription", clientHandler.Unsubscribe)
	}
}
