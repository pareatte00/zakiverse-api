// Package challenge knows what there is to do in the game, how far each player
// is, and what it pays.
package challenge

import (
	"github.com/zakiverse/zakiverse-api/config"
	"github.com/zakiverse/zakiverse-api/src/repository"
)

type Dependency struct {
	Config     config.ConfigConstant
	Repository *repository.Repository
}

type Service struct {
	config     config.ConfigConstant
	repository *repository.Repository
	opened     openedCache
}

func New(d Dependency) *Service {
	return &Service{config: d.Config, repository: d.Repository}
}
