package domain

import "time"

type ReportType string

const (
	ReportSurveyAnalysis     ReportType = "SURVEY_ANALYSIS"
	ReportTrafficSafety      ReportType = "TRAFFIC_SAFETY"
	ReportCrimeStatistics    ReportType = "CRIME_STATISTICS"
	ReportResidenceStatistics ReportType = "RESIDENCE_STATISTICS"
)

type Report struct {
	ID          string     `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Type        ReportType `json:"type" db:"type"`
	SourceID    string     `json:"sourceId" db:"source_id"`
	Content     string     `json:"content" db:"content"`
	GeneratedBy string     `json:"generatedBy" db:"generated_by"`
	GeneratedAt time.Time  `json:"generatedAt" db:"generated_at"`
}

type ReportDispatchStatus string

const (
	ReportDispatchPending ReportDispatchStatus = "PENDING"
	ReportDispatchSent    ReportDispatchStatus = "SENT"
	ReportDispatchFailed  ReportDispatchStatus = "FAILED"
)

type ReportDispatch struct {
	ID          string               `json:"id" db:"id"`
	ReportID    string               `json:"reportId" db:"report_id"`
	Target      string               `json:"target" db:"target"` // MUP
	Status      ReportDispatchStatus `json:"status" db:"status"`
	DispatchedAt *time.Time          `json:"dispatchedAt,omitempty" db:"dispatched_at"`
}