package service

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/integration"
	"tis-euprava/mup-gradjani/internal/repository"
)

type PaymentService struct {
	payments  repository.PaymentRepository
	requests  repository.RequestRepository
	validate  *ValidationService
	zzsClient *integration.ZZSClient
}

func NewPaymentService(payRepo repository.PaymentRepository, reqRepo repository.RequestRepository) *PaymentService {
	return &PaymentService{payments: payRepo, requests: reqRepo, validate: NewValidationService()}
}

func (s *PaymentService) SetZZSClient(client *integration.ZZSClient) {
	s.zzsClient = client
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

	// Slanje eventa ka ZZS-u
	if s.zzsClient != nil {
		event := &domain.IntegrationEvent{
			EventID:   uuid.NewString(),
			EventType: domain.EventTypePaymentCompleted,
			RequestID: requestID,
			CitizenID: req.CitizenID,
			Amount:    &p.Amount,
			Timestamp: time.Now().UTC(),
		}
		go func() {
			if err := s.zzsClient.SendEvent(event); err != nil {
				log.Printf("[ERROR] Failed to send PAYMENT_COMPLETED event: %v", err)
			}
		}()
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
