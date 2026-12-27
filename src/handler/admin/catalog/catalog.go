package catalog

import (
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/service"
)

type Handler struct {
	config     config.ConfigConstant
	credential config.ConfigCredential
	service    *service.Service
}

type Dependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Service    *service.Service
}

func New(d Dependency) Handler {
	return Handler{
		config:     d.Config,
		credential: d.Credential,
		service:    d.Service,
	}
}

const defaultLimit = 10

func limitOr(limit int) int {
	if limit == 0 {
		return defaultLimit
	}
	return limit
}
