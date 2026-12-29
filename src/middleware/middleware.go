package middleware

import (
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/core/activity"
	"github.com/zakiverse/zakiverse-api/core/permission"
	"github.com/zakiverse/zakiverse-api/src/outbound"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type Middleware struct {
	config     config.ConfigConstant
	credential config.ConfigCredential
	service    *service.Service
	outbound   *outbound.Outbound
	permission permission.Resolver
	activity   *activity.Tracker
}

type Dependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Service    *service.Service
	Outbound   *outbound.Outbound
	Permission permission.Resolver
	Activity   *activity.Tracker
}

func New(d Dependency) *Middleware {
	return &Middleware{
		config:     d.Config,
		credential: d.Credential,
		service:    d.Service,
		outbound:   d.Outbound,
		permission: d.Permission,
		activity:   d.Activity,
	}
}
