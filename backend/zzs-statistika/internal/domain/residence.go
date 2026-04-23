package domain

import "time"

type ResidenceStatistic struct {
	ID             string    `json:"id" db:"id"`
	SourceBatchID  string    `json:"sourceBatchId" db:"source_batch_id"`
	Region         string    `json:"region" db:"region"`
	Municipality   string    `json:"municipality" db:"municipality"`
	Population     int       `json:"population" db:"population"`
	ReferenceDate  time.Time `json:"referenceDate" db:"reference_date"`
	ImportedAt     time.Time `json:"importedAt" db:"imported_at"`
}