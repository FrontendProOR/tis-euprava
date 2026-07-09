package service

import (
	"errors"
	"strings"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrOffenseNotFound   = errors.New("offense not found")
	ErrOffenseNotPayable = errors.New("offense is not payable")
)

// OffenseService handles officer entry of offenses (aggregate + individual) and the
// citizen fine-payment flow. It writes directly through repositories for the fine flow
// so it bypasses the document fee map and officer workflow rules.
type OffenseService struct {
	offenses     repository.OffenseRepository
	stats        *repository.PostgresStatsRepository
	requests     repository.RequestRepository
	payments     repository.PaymentRepository
	appointments repository.AppointmentRepository
}

func NewOffenseService(
	offenses repository.OffenseRepository,
	stats *repository.PostgresStatsRepository,
	requests repository.RequestRepository,
	payments repository.PaymentRepository,
	appointments repository.AppointmentRepository,
) *OffenseService {
	return &OffenseService{offenses: offenses, stats: stats, requests: requests, payments: payments, appointments: appointments}
}

// AddAggregate stores a manually-entered aggregate count by region/type/date (UC 2.1/2.2).
func (s *OffenseService) AddAggregate(kind domain.OffenseKind, offenseType, region, municipality string, count int, refDate time.Time) error {
	offenseType = strings.TrimSpace(offenseType)
	region = strings.TrimSpace(region)
	if offenseType == "" || region == "" {
		return errors.New("offenseType and region are required")
	}
	if count <= 0 {
		return errors.New("count must be > 0")
	}
	switch kind {
	case domain.OffenseViolation:
		return s.stats.AddViolation(offenseType, region, strings.TrimSpace(municipality), count, refDate)
	case domain.OffenseCrime:
		return s.stats.AddCrime(offenseType, region, strings.TrimSpace(municipality), count, refDate)
	default:
		return errors.New("invalid kind")
	}
}

// AddIndividual records an offense committed by a specific citizen (UC 2.3).
func (s *OffenseService) AddIndividual(citizenID string, kind domain.OffenseKind, offenseType, region, municipality, description string, fine float64, refDate time.Time) (*domain.CitizenOffense, error) {
	citizenID = strings.TrimSpace(citizenID)
	offenseType = strings.TrimSpace(offenseType)
	if citizenID == "" {
		return nil, errors.New("citizenId is required")
	}
	if offenseType == "" {
		return nil, errors.New("offenseType is required")
	}
	if kind != domain.OffenseViolation && kind != domain.OffenseCrime {
		return nil, errors.New("invalid kind")
	}
	if fine < 0 {
		return nil, errors.New("fine must be >= 0")
	}
	if refDate.IsZero() {
		refDate = time.Now().UTC()
	}

	o := &domain.CitizenOffense{
		ID:            uuid.NewString(),
		CitizenID:     citizenID,
		Kind:          kind,
		OffenseType:   offenseType,
		Region:        strings.TrimSpace(region),
		Municipality:  strings.TrimSpace(municipality),
		Description:   strings.TrimSpace(description),
		FineAmount:    fine,
		Status:        domain.OffenseUnpaid,
		ReferenceDate: refDate,
		CreatedAt:     time.Now().UTC(),
	}
	if err := s.offenses.Create(o); err != nil {
		return nil, err
	}
	return o, nil
}

func (s *OffenseService) ListAll() ([]domain.CitizenOffense, error) { return s.offenses.ListAll() }

func (s *OffenseService) ListByCitizen(citizenID string) ([]domain.CitizenOffense, error) {
	return s.offenses.ListByCitizen(citizenID)
}

// PayOffense pays a citizen's unpaid offense (UC 3.2): it creates a fine-payment request,
// a completed payment, and a non-cancelable appointment, then marks the offense paid.
func (s *OffenseService) PayOffense(offenseID, citizenID string) (*domain.CitizenOffense, error) {
	o, err := s.offenses.FindByID(offenseID)
	if err != nil {
		return nil, ErrOffenseNotFound
	}
	if o.CitizenID != citizenID {
		return nil, errors.New("offense does not belong to this citizen")
	}
	if o.Status == domain.OffensePaid {
		return nil, errors.New("offense is already paid")
	}
	if o.FineAmount <= 0 {
		return nil, ErrOffenseNotPayable
	}

	now := time.Now().UTC()

	req := &domain.ServiceRequest{
		ID:          uuid.NewString(),
		CitizenID:   citizenID,
		Type:        domain.RequestTypeFinePayment,
		Status:      domain.RequestApproved,
		SubmittedAt: now,
	}
	if err := s.requests.Create(req); err != nil {
		return nil, err
	}

	pay := &domain.Payment{
		ID:        uuid.NewString(),
		RequestID: req.ID,
		Amount:    o.FineAmount,
		Reference: GeneratePaymentReference(req.ID),
		Status:    domain.PaymentPaid,
		PaidAt:    &now,
	}
	if err := s.payments.Create(pay); err != nil {
		return nil, err
	}

	// Non-cancelable appointment, 5 days out at 10:00.
	apptTime := time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, time.UTC).AddDate(0, 0, 5)
	appt := &domain.Appointment{
		ID:            uuid.NewString(),
		CitizenID:     citizenID,
		RequestID:     req.ID,
		DateTime:      apptTime,
		PoliceStation: "Prekršajni sud / MUP",
		Status:        domain.AppointmentScheduled,
	}
	if err := s.appointments.Create(appt); err != nil {
		return nil, err
	}

	if err := s.offenses.MarkPaid(o.ID, req.ID); err != nil {
		return nil, err
	}

	o.Status = domain.OffensePaid
	o.RequestID = &req.ID
	return o, nil
}
