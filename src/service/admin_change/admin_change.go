// Package adminchange keeps the history of what admins changed.
package adminchange

import (
	"github.com/zakiverse/zakiverse-api/src/repository"
)

type Dependency struct {
	Repository *repository.Repository
}

type Service struct {
	repository *repository.Repository
}

func New(d Dependency) *Service {
	return &Service{repository: d.Repository}
}
