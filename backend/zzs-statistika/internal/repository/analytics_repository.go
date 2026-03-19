package repository

import "tis-euprava/zzs-statistika/internal/domain"

type AnalyticsRepository interface {
	GetOverview() (*domain.AnalyticsOverview, error)
	GetRequestsByType() ([]domain.RequestsByType, error)
	GetViolationCountByType() ([]domain.AnalyticsResult, error)
	GetSurveyParticipation() ([]domain.AnalyticsResult, error)
}
