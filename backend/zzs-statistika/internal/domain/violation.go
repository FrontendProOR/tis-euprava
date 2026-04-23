package domain

import "time"

type ViolationRecord struct {
	ID             string    `json:"id" db:"id"`
	SourceBatchID  string    `json:"sourceBatchId" db:"source_batch_id"`
	ViolationType  string    `json:"violationType" db:"violation_type"`
	Region         string    `json:"region" db:"region"`
	Municipality   string    `json:"municipality" db:"municipality"`
	Count          int       `json:"count" db:"count"`
	ReferenceDate  time.Time `json:"referenceDate" db:"reference_date"`
	ImportedAt     time.Time `json:"importedAt" db:"imported_at"`
}

type CrimeRecord struct {
	ID             string    `json:"id" db:"id"`
	SourceBatchID  string    `json:"sourceBatchId" db:"source_batch_id"`
	CrimeType      string    `json:"crimeType" db:"crime_type"`
	Region         string    `json:"region" db:"region"`
	Municipality   string    `json:"municipality" db:"municipality"`
	Count          int       `json:"count" db:"count"`
	ReferenceDate  time.Time `json:"referenceDate" db:"reference_date"`
	ImportedAt     time.Time `json:"importedAt" db:"imported_at"`
}

type TrafficSafetyStatistic struct {
	ID            string    `json:"id" db:"id"`
	PeriodFrom    time.Time `json:"periodFrom" db:"period_from"`
	PeriodTo      time.Time `json:"periodTo" db:"period_to"`
	Region        string    `json:"region" db:"region"`
	TotalCount    int       `json:"totalCount" db:"total_count"`
	GeneratedAt   time.Time `json:"generatedAt" db:"generated_at"`
}

type MUPImportBatch struct {
	ID          string    `json:"id" db:"id"`
	DataType    string    `json:"dataType" db:"data_type"` // VIOLATION / CRIME / RESIDENCE
	ImportedBy  string    `json:"importedBy" db:"imported_by"`
	ImportedAt  time.Time `json:"importedAt" db:"imported_at"`
	Source      string    `json:"source" db:"source"`
}