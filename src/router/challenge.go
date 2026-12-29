package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	clientchallenge "github.com/zakiverse/zakiverse-api/src/handler/client/challenge"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type ChallengeDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Challenge(router *gin.RouterGroup, d ChallengeDependency) {
	clientHandler := clientchallenge.New(clientchallenge.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("challenge", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
		auth.POST("check", clientHandler.Check)
		auth.POST("claim", clientHandler.Claim)
		auth.GET("set", clientHandler.FindSets)
		auth.POST("set/:code/try", clientHandler.TrySet)
		auth.POST("set/:code/hint", clientHandler.BuyHint)
	}
}
