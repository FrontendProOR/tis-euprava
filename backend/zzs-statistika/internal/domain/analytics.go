package domain

import "time"

type AnalyticsSourceType string

const (
	AnalyticsSourceSurvey     AnalyticsSourceType = "SURVEY"
	AnalyticsSourceViolation  AnalyticsSourceType = "VIOLATION"
	AnalyticsSourceCrime      AnalyticsSourceType = "CRIME"
	AnalyticsSourceResidence  AnalyticsSourceType = "RESIDENCE"
	AnalyticsSourceTraffic    AnalyticsSourceType = "TRAFFIC_SAFETY"
)

type AnalyticsRun struct {
	ID          string              `json:"id" db:"id"`
	SourceType  AnalyticsSourceType `json:"sourceType" db:"source_type"`
	SourceID    string              `json:"sourceId" db:"source_id"`
	ExecutedBy  string              `json:"executedBy" db:"executed_by"`
	ExecutedAt  time.Time           `json:"executedAt" db:"executed_at"`
	Status      string              `json:"status" db:"status"`
}

type AggregationResult struct {
	ID            string    `json:"id" db:"id"`
	AnalyticsRunID string   `json:"analyticsRunId" db:"analytics_run_id"`
	MetricName    string    `json:"metricName" db:"metric_name"`
	MetricValue   string    `json:"metricValue" db:"metric_value"`
	CreatedAt     time.Time `json:"createdAt" db:"created_at"`
}

type DashboardWidget struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Value     string `json:"value"`
	ChartType string `json:"chartType"`
}

type DashboardView struct {
	Title   string            `json:"title"`
	Widgets []DashboardWidget `json:"widgets"`
}