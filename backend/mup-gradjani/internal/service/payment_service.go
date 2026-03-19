package service

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/repository"
)

type PaymentService struct {
	payments repository.PaymentRepository
	requests repository.RequestRepository
	validate *ValidationService
}

func NewPaymentService(payRepo repository.PaymentRepository, reqRepo repository.RequestRepository) *PaymentService {
	return &PaymentService{payments: payRepo, requests: reqRepo, validate: NewValidationService()}
}

// Pay marks payment as PAID immediately (demo-friendly).
func (s *PaymentService) Pay(requestID string, amount float64, reference string) (*domain.Payment, error) {
	if err := s.validate.ValidatePayment(requestID, amount); err != nil {
		return nil, err
	}

	req, err := s.requests.FindByID(requestID)
	if err != nil {
		return nil, errors.New("request not found")
	}
	if req.Status == domain.RequestRejected {
		return nil, errors.New("payment is not allowed for rejected request")
	}

	if existing, existingErr := s.payments.FindByRequestID(requestID); existingErr == nil && existing != nil {
		return nil, errors.New("payment already exists for this request")
	} else if existingErr != nil && !errors.Is(existingErr, sql.ErrNoRows) {
		return nil, existingErr
	}

	expectedAmount, ok := FeeForRequestType(req.Type)
	if !ok {
		return nil, errors.New("unsupported request type")
	}
	if amount != expectedAmount {
		return nil, fmt.Errorf("invalid payment amount, expected %.0f RSD", expectedAmount)
	}

	if reference == "" {
		reference = GeneratePaymentReference(requestID)
	}

	now := time.Now().UTC()
	p := &domain.Payment{
		ID:        uuid.NewString(),
		RequestID: requestID,
		Amount:    amount,
		Reference: reference,
		Status:    domain.PaymentPaid,
		PaidAt:    &now,
	}

	if err := s.payments.Create(p); err != nil {
		return nil, err
	}
	if req.Status == domain.RequestSubmitted {
		_ = s.requests.UpdateStatus(requestID, domain.RequestInProcess)
	}
	return p, nil
}

func (s *PaymentService) GetByRequestID(requestID string) (*domain.Payment, error) {
	return s.payments.FindByRequestID(requestID)
}

func (s *PaymentService) ListByCitizenID(citizenID string) ([]*domain.Payment, error) {
	return s.payments.ListByCitizenID(citizenID)
}

func (s *PaymentService) ListAll() ([]*domain.Payment, error) {
	return s.payments.ListAll()
}
