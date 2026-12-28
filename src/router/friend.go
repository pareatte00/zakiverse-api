package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	clientfriend "github.com/zakiverse/zakiverse-api/src/handler/client/friend"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type FriendDependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Friend(router *gin.RouterGroup, d FriendDependency) {
	clientHandler := clientfriend.New(clientfriend.Dependency{
		Config:     d.Config,
		Credential: d.Credential,
		Service:    d.Service,
	})

	auth := router.Group("friend", d.Middleware.AuthFirebase)
	{
		auth.GET("", clientHandler.FindAll)
		auth.GET("search", clientHandler.Search)
		auth.POST(":id", clientHandler.AddOne)
		auth.DELETE(":id", clientHandler.RemoveOne)
	}
}
