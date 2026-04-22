package service

import (
	"errors"
	"strings"
	"time"

	"tis-euprava/zzs-statistika/internal/domain"
	"tis-euprava/zzs-statistika/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrImportValidation    = errors.New("import validation error")
	ErrBatchNotFound       = errors.New("import batch not found")
	ErrNoViolationData     = errors.New("no violation data available")
)

type ViolationService struct {
	repo          repository.ViolationRepository
	anonymization *AnonymizationService
}

func NewViolationService(repo repository.ViolationRepository, anonymization *AnonymizationService) *ViolationService {
	return &ViolationService{
		repo:          repo,
		anonymization: anonymization,
	}
}

// ImportViolationsFromMUP stores a batch of traffic violation records received from MUP.
func (s *ViolationService) ImportViolationsFromMUP(importedBy string, records []domain.ViolationRecord) (*domain.MUPImportBatch, error) {
	importedBy = strings.TrimSpace(importedBy)
	if importedBy == "" {
		return nil, errors.New("importedBy is required")
	}
	if len(records) == 0 {
		return nil, ErrImportValidation
	}

	batch := &domain.MUPImportBatch{
		ID:         uuid.NewString(),
		DataType:   "VIOLATION",
		ImportedBy: importedBy,
		ImportedAt: time.Now().UTC(),
		Source:     "MUP",
	}

	if err := s.repo.CreateImportBatch(batch); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	for i := range records {
		if err := s.validateViolationRecord(&records[i]); err != nil {
			return nil, err
		}
		records[i].ID = uuid.NewString()
		records[i].SourceBatchID = batch.ID
		records[i].ImportedAt = now
	}

	records = s.anonymization.AnonymizeViolationRecords(records)

	if err := s.repo.SaveViolations(records); err != nil {
		return nil, err
	}

	return batch, nil
}

// ImportCrimeFromMUP stores a batch of crime records received from MUP.
func (s *ViolationService) ImportCrimeFromMUP(importedBy string, records []domain.CrimeRecord) (*domain.MUPImportBatch, error) {
	importedBy = strings.TrimSpace(importedBy)
	if importedBy == "" {
		return nil, errors.New("importedBy is required")
	}
	if len(records) == 0 {
		return nil, ErrImportValidation
	}

	batch := &domain.MUPImportBatch{
		ID:         uuid.NewString(),
		DataType:   "CRIME",
		ImportedBy: importedBy,
		ImportedAt: time.Now().UTC(),
		Source:     "MUP",
	}

	if err := s.repo.CreateImportBatch(batch); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	for i := range records {
		if err := s.validateCrimeRecord(&records[i]); err != nil {
			return nil, err
		}
		records[i].ID = uuid.NewString()
		records[i].SourceBatchID = batch.ID
		records[i].ImportedAt = now
	}

	records = s.anonymization.AnonymizeCrimeRecords(records)

	if err := s.repo.SaveCrimeRecords(records); err != nil {
		return nil, err
	}

	return batch, nil
}

// ImportResidenceFromMUP stores a batch of residence statistics received from MUP.
func (s *ViolationService) ImportResidenceFromMUP(importedBy string, records []domain.ResidenceStatistic) (*domain.MUPImportBatch, error) {
	importedBy = strings.TrimSpace(importedBy)
	if importedBy == "" {
		return nil, errors.New("importedBy is required")
	}
	if len(records) == 0 {
		return nil, ErrImportValidation
	}

	batch := &domain.MUPImportBatch{
		ID:         uuid.NewString(),
		DataType:   "RESIDENCE",
		ImportedBy: importedBy,
		ImportedAt: time.Now().UTC(),
		Source:     "MUP",
	}

	if err := s.repo.CreateImportBatch(batch); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	for i := range records {
		if err := s.validateResidenceRecord(&records[i]); err != nil {
			return nil, err
		}
		records[i].ID = uuid.NewString()
		records[i].SourceBatchID = batch.ID
		records[i].ImportedAt = now
	}

	records = s.anonymization.AnonymizeResidenceStatistics(records)

	if err := s.repo.SaveResidenceStatistics(records); err != nil {
		return nil, err
	}

	return batch, nil
}

func (s *ViolationService) ListViolations() ([]domain.ViolationRecord, error) {
	return s.repo.ListViolations()
}

func (s *ViolationService) ListCrimeRecords() ([]domain.CrimeRecord, error) {
	return s.repo.ListCrimeRecords()
}

func (s *ViolationService) ListResidenceStatistics() ([]domain.ResidenceStatistic, error) {
	return s.repo.ListResidenceStatistics()
}

func (s *ViolationService) GetBatchByID(id string) (*domain.MUPImportBatch, error) {
	batch, err := s.repo.FindImportBatchByID(id)
	if err != nil {
		return nil, ErrBatchNotFound
	}
	return batch, nil
}

// GenerateTrafficSafetyStatistics aggregates violation data by region for a given period.
func (s *ViolationService) GenerateTrafficSafetyStatistics(periodFrom, periodTo time.Time) ([]domain.TrafficSafetyStatistic, error) {
	records, err := s.repo.ListViolations()
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, ErrNoViolationData
	}

	type bucket struct {
		region string
		total  int
	}

	aggregated := make(map[string]int)
	for _, record := range records {
		if record.ReferenceDate.Before(periodFrom) || record.ReferenceDate.After(periodTo) {
			continue
		}
		region := strings.TrimSpace(record.Region)
		if region == "" {
			region = "UNKNOWN"
		}
		aggregated[region] += record.Count
	}

	stats := make([]domain.TrafficSafetyStatistic, 0, len(aggregated))
	now := time.Now().UTC()

	for region, total := range aggregated {
		stat := domain.TrafficSafetyStatistic{
			ID:          uuid.NewString(),
			PeriodFrom:  periodFrom,
			PeriodTo:    periodTo,
			Region:      region,
			TotalCount:  total,
			GeneratedAt: now,
		}

		if err := s.repo.CreateTrafficSafetyStatistic(&stat); err != nil {
			return nil, err
		}

		stats = append(stats, stat)
	}

	return stats, nil
}

func (s *ViolationService) ListTrafficSafetyStatistics() ([]domain.TrafficSafetyStatistic, error) {
	return s.repo.ListTrafficSafetyStatistics()
}

func (s *ViolationService) validateViolationRecord(record *domain.ViolationRecord) error {
	if record == nil {
		return errors.New("violation record is nil")
	}
	record.ViolationType = strings.TrimSpace(record.ViolationType)
	record.Region = strings.TrimSpace(record.Region)
	record.Municipality = strings.TrimSpace(record.Municipality)

	if record.ViolationType == "" {
		return errors.New("violationType is required")
	}
	if record.Region == "" {
		return errors.New("region is required")
	}
	if record.Count < 0 {
		return errors.New("count must be >= 0")
	}
	if record.ReferenceDate.IsZero() {
		return errors.New("referenceDate is required")
	}
	return nil
}

func (s *ViolationService) validateCrimeRecord(record *domain.CrimeRecord) error {
	if record == nil {
		return errors.New("crime record is nil")
	}
	record.CrimeType = strings.TrimSpace(record.CrimeType)
	record.Region = strings.TrimSpace(record.Region)
	record.Municipality = strings.TrimSpace(record.Municipality)

	if record.CrimeType == "" {
		return errors.New("crimeType is required")
	}
	if record.Region == "" {
		return errors.New("region is required")
	}
	if record.Count < 0 {
		return errors.New("count must be >= 0")
	}
	if record.ReferenceDate.IsZero() {
		return errors.New("referenceDate is required")
	}
	return nil
}

func (s *ViolationService) validateResidenceRecord(record *domain.ResidenceStatistic) error {
	if record == nil {
		return errors.New("residence record is nil")
	}
	record.Region = strings.TrimSpace(record.Region)
	record.Municipality = strings.TrimSpace(record.Municipality)

	if record.Region == "" {
		return errors.New("region is required")
	}
	if record.Population < 0 {
		return errors.New("population must be >= 0")
	}
	if record.ReferenceDate.IsZero() {
		return errors.New("referenceDate is required")
	}
	return nil
}