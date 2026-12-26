package monitoring

import (
	"context"

	"github.com/zakiverse/zakiverse-api/core/cst"
	"github.com/zakiverse/zakiverse-api/logger"
)

type Readiness struct {
	Ready    bool `json:"ready"`
	Database bool `json:"database"`
}

// Readiness is the public, detail-free signal for the /health/ready probe. No
// error strings — the endpoint is unauthenticated; the reason goes to the log.
func (s *Service) Readiness(ctx context.Context) Readiness {
	err := s.repository.Ping(ctx)
	s.logHealthChange(err)
	return Readiness{Ready: err == nil, Database: err == nil}
}

// logHealthChange logs only when the database goes up or down: the probe runs
// every few seconds and a line per failure would bury the outage.
func (s *Service) logHealthChange(err error) {
	s.healthMu.Lock()
	defer s.healthMu.Unlock()

	up := err == nil
	if s.databaseUp != nil && *s.databaseUp == up {
		return
	}
	s.databaseUp = &up
	if up {
		logger.Info("Database reachable")
		return
	}
	logger.Error("Database unreachable", logger.Field(cst.LoggerKeyError, err))
}
