package service

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"tis-euprava/zzs-statistika/internal/domain"

	"github.com/google/uuid"
)

type AnonymizationService struct{}

func NewAnonymizationService() *AnonymizationService {
	return &AnonymizationService{}
}

// GenerateAnonymousToken creates a stable anonymous token for survey submissions.
// It is intentionally non-reversible for project purposes.
func (s *AnonymizationService) GenerateAnonymousToken() string {
	raw := uuid.NewString() + time.Now().UTC().Format(time.RFC3339Nano)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// AnonymizeSurveyResponse strips personally identifying response data.
// For this project, respondent email is removed and response is marked as anonymized.
func (s *AnonymizationService) AnonymizeSurveyResponse(response *domain.SurveyResponse) *domain.SurveyResponse {
	if response == nil {
		return nil
	}

	response.RespondentEmail = ""
	response.Anonymized = true

	if strings.TrimSpace(response.AnonymousToken) == "" {
		response.AnonymousToken = s.GenerateAnonymousToken()
	}

	return response
}

// AnonymizeViolationRecords returns records normalized for analytics use.
// Current implementation trims string noise and leaves only statistical fields.
func (s *AnonymizationService) AnonymizeViolationRecords(records []domain.ViolationRecord) []domain.ViolationRecord {
	out := make([]domain.ViolationRecord, 0, len(records))
	for _, record := range records {
		record.ViolationType = strings.TrimSpace(record.ViolationType)
		record.Region = strings.TrimSpace(record.Region)
		record.Municipality = strings.TrimSpace(record.Municipality)
		out = append(out, record)
	}
	return out
}

// AnonymizeCrimeRecords returns crime records prepared for aggregate analytics only.
func (s *AnonymizationService) AnonymizeCrimeRecords(records []domain.CrimeRecord) []domain.CrimeRecord {
	out := make([]domain.CrimeRecord, 0, len(records))
	for _, record := range records {
		record.CrimeType = strings.TrimSpace(record.CrimeType)
		record.Region = strings.TrimSpace(record.Region)
		record.Municipality = strings.TrimSpace(record.Municipality)
		out = append(out, record)
	}
	return out
}

// AnonymizeResidenceStatistics returns residence data normalized for aggregate analytics.
// Residence statistics are already aggregate by nature, so this mainly standardizes fields.
func (s *AnonymizationService) AnonymizeResidenceStatistics(records []domain.ResidenceStatistic) []domain.ResidenceStatistic {
	out := make([]domain.ResidenceStatistic, 0, len(records))
	for _, record := range records {
		record.Region = strings.TrimSpace(record.Region)
		record.Municipality = strings.TrimSpace(record.Municipality)
		out = append(out, record)
	}
	return out
}