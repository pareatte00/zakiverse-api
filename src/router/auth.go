package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	clientauth "github.com/zakiverse/zakiverse-api/src/handler/client/auth"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type AuthDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Auth(router *gin.RouterGroup, d AuthDependency) {
	clientHandler := clientauth.New(clientauth.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	r := router.Group("auth")
	{
		r.POST("native", clientHandler.Login)
		r.POST("discord", clientHandler.LoginDiscord)
	}
}
