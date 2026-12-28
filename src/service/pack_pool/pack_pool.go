package packpool

import (
	"database/sql"

	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/outbound"
	"github.com/zakiverse/zakiverse-api/src/repository"
	"github.com/zakiverse/zakiverse-api/src/service/push"
)

type Dependency struct {
	Config     config.ConfigConstant
	Credential config.ConfigCredential
	Database   *sql.DB
	Repository *repository.Repository
	Outbound   *outbound.Outbound
	Push       *push.Service
}

type Service struct {
	config     config.ConfigConstant
	credential config.ConfigCredential
	database   *sql.DB
	repository *repository.Repository
	outbound   *outbound.Outbound
	push       *push.Service
}

func New(d Dependency) *Service {
	return &Service{
		config:     d.Config,
		credential: d.Credential,
		database:   d.Database,
		repository: d.Repository,
		outbound:   d.Outbound,
		push:       d.Push,
	}
}
