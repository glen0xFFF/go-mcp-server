package service

import (
	"time"

	"mcp-server-go/config"
)

type HealthService struct {
	cfg   config.Config
	clock Clock
}

type HealthStatus struct {
	Status       string
	TimestampUTC string
	ServerName   string
	Version      string
}

func NewHealthService(cfg config.Config) HealthService {
	return HealthService{cfg: cfg, clock: SystemClock{}}
}

func NewHealthServiceWithClock(cfg config.Config, clock Clock) HealthService {
	if clock == nil {
		clock = SystemClock{}
	}
	return HealthService{cfg: cfg, clock: clock}
}

func (s HealthService) Status() HealthStatus {
	now := s.clock.Now().UTC()
	return HealthStatus{
		Status:       "ok",
		TimestampUTC: now.Format(time.RFC3339),
		ServerName:   s.cfg.ServerName,
		Version:      s.cfg.Version,
	}
}
