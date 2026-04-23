package repository

import "tis-euprava/zzs-statistika/internal/domain"

type ViolationRepository interface {
	CreateImportBatch(batch *domain.MUPImportBatch) error
	FindImportBatchByID(id string) (*domain.MUPImportBatch, error)

	SaveViolations(records []domain.ViolationRecord) error
	ListViolations() ([]domain.ViolationRecord, error)
	ListViolationsByBatchID(batchID string) ([]domain.ViolationRecord, error)

	SaveCrimeRecords(records []domain.CrimeRecord) error
	ListCrimeRecords() ([]domain.CrimeRecord, error)
	ListCrimeRecordsByBatchID(batchID string) ([]domain.CrimeRecord, error)

	SaveResidenceStatistics(records []domain.ResidenceStatistic) error
	ListResidenceStatistics() ([]domain.ResidenceStatistic, error)
	ListResidenceStatisticsByBatchID(batchID string) ([]domain.ResidenceStatistic, error)

	CreateTrafficSafetyStatistic(stat *domain.TrafficSafetyStatistic) error
	ListTrafficSafetyStatistics() ([]domain.TrafficSafetyStatistic, error)
}