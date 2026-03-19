package service

import (
	"tis-euprava/zzs-statistika/internal/domain"
	"tis-euprava/zzs-statistika/internal/repository"
)

type AnalyticsService struct {
	repo repository.AnalyticsRepository
}

func NewAnalyticsService(repo repository.AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{repo: repo}
}

func (s *AnalyticsService) GetOverview() (*domain.AnalyticsOverview, error) {
	return s.repo.GetOverview()
}

func (s *AnalyticsService) GetRequestsByType() ([]domain.RequestsByType, error) {
	return s.repo.GetRequestsByType()
}
