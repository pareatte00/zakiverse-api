package router

import (
	"github.com/gin-gonic/gin"
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/middleware"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type Dependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Router     *gin.Engine
	Middleware *middleware.Middleware
	Service    *service.Service
}

func Bind(d Dependency) {
	router := d.Router

	// Recovery sits last so trace_id and the route template exist when it fires,
	// and so a caught panic still lets RequestLog emit its access-log line.
	router.Use(d.Middleware.RequestLog, d.Middleware.Trace, d.Middleware.GetLocale, d.Middleware.Recovery)

	router.NoRoute(empty)
	router.GET("health", health)
	router.HEAD("health", health)
	router.GET("health/ready", ready(d.Service))
	if d.Config.Application.EnableDocs {
		Docs(router, d.Middleware)
	}
	McpServer(router, d.Service)

	v1 := router.Group("v1")
	v1.Use(d.Middleware.AuthSystemServiceKey, d.Middleware.MarkActivity)

	Auth(v1, AuthDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Account(v1, AccountDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Anime(v1, AnimeDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Card(v1, CardDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	CardTag(v1, CardTagDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Catalog(v1, CatalogDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Challenge(v1, ChallengeDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Change(v1, ChangeDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	CheckIn(v1, CheckInDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	CheckInPlan(v1, CheckInPlanDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Echo(v1, EchoDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Friend(v1, FriendDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Inbox(v1, InboxDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Mcp(v1, McpDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Mission(v1, MissionDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Pack(v1, PackDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	PackPool(v1, PackPoolDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Profile(v1, ProfileDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	Push(v1, PushDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
	UserCard(v1, UserCardDependency{
		Config:     d.Config,
		Credential: d.Credential,
		Middleware: d.Middleware,
		Service:    d.Service,
	})
}
