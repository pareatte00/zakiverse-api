package monitoring

import (
	"sync"

	"github.com/zakiverse/zakiverse-api/src/repository"
)

type Dependency struct {
	Repository *repository.Repository
}

type Service struct {
	repository *repository.Repository

	healthMu sync.Mutex
	// databaseUp is the last probe's result; nil until the first probe.
	databaseUp *bool
}

func New(d Dependency) *Service {
	return &Service{repository: d.Repository}
}
