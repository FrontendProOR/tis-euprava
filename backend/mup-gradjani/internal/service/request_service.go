package service

import (
	"database/sql"
	"errors"
	"log"
	"strings"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/integration"
	"tis-euprava/mup-gradjani/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrNotFound      = errors.New("request not found")
	ErrInvalidStatus = errors.New("invalid status")
)

type RequestService struct {
	repo         repository.RequestRepository
	paymentsRepo repository.PaymentRepository
	apptRepo     repository.AppointmentRepository
	zzsClient    *integration.ZZSClient
}

func NewRequestService(repo repository.RequestRepository, paymentsRepo repository.PaymentRepository, apptRepo repository.AppointmentRepository) *RequestService {
	return &RequestService{repo: repo, paymentsRepo: paymentsRepo, apptRepo: apptRepo}
}

func (s *RequestService) SetZZSClient(client *integration.ZZSClient) {
	s.zzsClient = client
}

func (s *RequestService) CreateRequest(citizenID string, reqType string, docData *domain.DocumentRequestData) (*domain.ServiceRequest, error) {
	if _, ok := FeeForRequestType(reqType); !ok {
		return nil, errors.New("unsupported request type")
	}
	if docData != nil {
		docData.Reason = strings.TrimSpace(docData.Reason)
	}

	req := &domain.ServiceRequest{
		ID:           uuid.NewString(),
		CitizenID:    citizenID,
		Type:         reqType,
		Status:       domain.RequestSubmitted,
		SubmittedAt:  time.Now().UTC(),
		DocumentData: docData,
	}

	if err := s.repo.Create(req); err != nil {
		return nil, err
	}

	// Slanje eventa ka ZZS-u
	if s.zzsClient != nil {
		event := &domain.IntegrationEvent{
			EventID:   uuid.NewString(),
			EventType: domain.EventTypeRequestCreated,
			RequestID: req.ID,
			CitizenID: citizenID,
			Timestamp: time.Now().UTC(),
		}
		go func() {
			if err := s.zzsClient.SendEvent(event); err != nil {
				log.Printf("[ERROR] Failed to send REQUEST_CREATED event: %v", err)
			}
		}()
	}

	return req, nil
}

func (s *RequestService) GetAll() ([]domain.ServiceRequest, error) {
	return s.repo.GetAll()
}

func (s *RequestService) GetAllByCitizen(citizenID string) ([]domain.ServiceRequest, error) {
	return s.repo.FindByCitizenID(citizenID)
}

func (s *RequestService) GetByID(id string) (*domain.ServiceRequest, error) {
	req, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrNotFound
	}
	return req, nil
}

func (s *RequestService) DeleteRequest(id string) error {
	current, err := s.repo.FindByID(id)
	if err != nil {
		return ErrNotFound
	}

	if current.Status == domain.RequestApproved {
		return errors.New("approved request cannot be canceled")
	}

	if err := s.repo.Delete(id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	return nil
}

// normalizeStatus omogućava da Postman šalje IN_PROGRESS,
// a da sistem čuva IN_PROCESS (kako je u domenu)
func normalizeStatus(status string) domain.RequestStatus {
	switch status {
	case "IN_PROGRESS":
		return domain.RequestInProcess
	default:
		return domain.RequestStatus(status)
	}
}

func (s *RequestService) UpdateStatus(id string, status string) (*time.Time, error) {
	current, err := s.repo.FindByID(id)
	if err != nil {
		return nil, ErrNotFound
	}

	newStatus := normalizeStatus(status)

	// dozvoljavamo ova 3 kroz PATCH:
	// IN_PROCESS (ili alias IN_PROGRESS), APPROVED, REJECTED
	switch newStatus {
	case domain.RequestInProcess, domain.RequestApproved, domain.RequestRejected:
		// ok
	default:
		return nil, ErrInvalidStatus
	}

	switch newStatus {
	case domain.RequestInProcess:
		if current.Status != domain.RequestSubmitted {
			return nil, errors.New("only SUBMITTED request can move to IN_PROCESS")
		}
	case domain.RequestApproved:
		if current.Status == domain.RequestRejected {
			return nil, errors.New("rejected request cannot be approved")
		}
		payment, payErr := s.paymentsRepo.FindByRequestID(id)
		if payErr != nil || payment == nil || payment.Status != domain.PaymentPaid {
			return nil, errors.New("request must be paid before approval")
		}
		appointment, apptErr := s.apptRepo.FindByRequestID(id)
		if apptErr != nil || appointment == nil || appointment.Status == domain.AppointmentCancelled {
			return nil, errors.New("request must have active appointment before approval")
		}
	case domain.RequestRejected:
		if current.Status == domain.RequestApproved {
			return nil, errors.New("request can be canceled only before approval")
		}
	}

	err = s.repo.UpdateStatus(id, newStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, ErrNotFound
	}

	// vraćamo processed_at samo kad je finalno stanje
	if newStatus == domain.RequestApproved || newStatus == domain.RequestRejected {
		now := time.Now().UTC()

		// Slanje eventa ka ZZS-u
		if s.zzsClient != nil {
			eventType := domain.EventTypeRequestApproved
			if newStatus == domain.RequestRejected {
				eventType = domain.EventTypeRequestRejected
			}
			event := &domain.IntegrationEvent{
				EventID:   uuid.NewString(),
				EventType: eventType,
				RequestID: id,
				CitizenID: current.CitizenID,
				Status:    string(newStatus),
				Timestamp: time.Now().UTC(),
			}
			go func() {
				if err := s.zzsClient.SendEvent(event); err != nil {
					log.Printf("[ERROR] Failed to send %s event: %v", eventType, err)
				}
			}()
		}

		return &now, nil
	}

	return nil, nil
}
