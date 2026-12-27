package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	clientaccount "github.com/zakiverse/zakiverse-api/src/handler/client/account"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type AccountDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Account(router *gin.RouterGroup, d AccountDependency) {
	clientHandler := clientaccount.New(clientaccount.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("account", d.Middleware.AuthFirebase)
	{
		auth.GET("me", clientHandler.Me)
		auth.GET("me/balance", clientHandler.MyBalance)
		auth.GET("me/card", clientHandler.MyCards)
	}
}
