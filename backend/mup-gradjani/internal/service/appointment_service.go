package service

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/repository"
)

var ErrFineAppointmentNonCancelable = errors.New("termin za plaćanje kazne se ne može otkazati")

type AppointmentService struct {
	repo     repository.AppointmentRepository
	requests repository.RequestRepository
	payments repository.PaymentRepository
}

func NewAppointmentService(repo repository.AppointmentRepository, requests repository.RequestRepository, payments repository.PaymentRepository) *AppointmentService {
	return &AppointmentService{repo: repo, requests: requests, payments: payments}
}

func (s *AppointmentService) Schedule(citizenID, requestID, policeStation string, dt time.Time) (*domain.Appointment, error) {
	if dt.Before(time.Now()) {
		return nil, errors.New("appointment date must be in the future")
	}

	req, err := s.requests.FindByID(requestID)
	if err != nil {
		return nil, errors.New("request not found")
	}
	if req.CitizenID != citizenID {
		return nil, errors.New("request does not belong to selected citizen")
	}
	if req.Status != domain.RequestInProcess {
		return nil, errors.New("appointment can be scheduled only for request in processing")
	}

	payment, err := s.payments.FindByRequestID(requestID)
	if err != nil || payment == nil || payment.Status != domain.PaymentPaid {
		return nil, errors.New("request must be paid before scheduling appointment")
	}

	if existing, existingErr := s.repo.FindByRequestID(requestID); existingErr == nil && existing != nil {
		return nil, errors.New("appointment already exists for this request")
	} else if existingErr != nil && !errors.Is(existingErr, sql.ErrNoRows) {
		return nil, existingErr
	}

	a := &domain.Appointment{
		ID:            uuid.NewString(),
		CitizenID:     citizenID,
		RequestID:     requestID,
		PoliceStation: policeStation,
		DateTime:      dt,
		Status:        domain.AppointmentScheduled,
	}
	if err := s.repo.Create(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *AppointmentService) ListAll() ([]domain.Appointment, error) {
	return s.repo.ListAll()
}

func (s *AppointmentService) ListByCitizen(citizenID string) ([]domain.Appointment, error) {
	return s.repo.FindByCitizenID(citizenID)
}

func (s *AppointmentService) Cancel(id string) error {
	appt, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}
	// Fine-payment appointments are mandatory and cannot be canceled.
	if req, reqErr := s.requests.FindByID(appt.RequestID); reqErr == nil && req.Type == domain.RequestTypeFinePayment {
		return ErrFineAppointmentNonCancelable
	}
	return s.repo.Delete(id)
}
