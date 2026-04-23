package repository

import "tis-euprava/zzs-statistika/internal/domain"

type AnalyticsRepository interface {
	GetOverview() (*domain.AnalyticsOverview, error)
	GetRequestsByType() ([]domain.RequestsByType, error)

	CreateAnalyticsRun(run *domain.AnalyticsRun) error
	UpdateAnalyticsRun(run *domain.AnalyticsRun) error
	FindAnalyticsRunByID(id string) (*domain.AnalyticsRun, error)
	ListAnalyticsRuns() ([]domain.AnalyticsRun, error)

	SaveAggregationResults(results []domain.AggregationResult) error
	ListAggregationResultsByRunID(runID string) ([]domain.AggregationResult, error)

	CreateReport(report *domain.Report) error
	FindReportByID(id string) (*domain.Report, error)
	ListReports() ([]domain.Report, error)

	CreateReportDispatch(dispatch *domain.ReportDispatch) error
	UpdateReportDispatch(dispatch *domain.ReportDispatch) error
	ListReportDispatches(reportID string) ([]domain.ReportDispatch, error)
}
