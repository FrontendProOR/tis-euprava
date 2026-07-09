package service

import (
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/repository"
)

// StatsService serves aggregated, non-personal MUP data to the ZZS service.
type StatsService struct {
	repo *repository.PostgresStatsRepository
}

func NewStatsService(repo *repository.PostgresStatsRepository) *StatsService {
	return &StatsService{repo: repo}
}

func (s *StatsService) Violations(from, to time.Time) ([]domain.ViolationAggregate, error) {
	return s.repo.AggregateViolations(from, to)
}

func (s *StatsService) Crime(from, to time.Time) ([]domain.CrimeAggregate, error) {
	return s.repo.AggregateCrime(from, to)
}

func (s *StatsService) Residence() ([]domain.ResidenceAggregate, error) {
	return s.repo.AggregateResidence()
}
