package service

import (
	"database/sql"
	"errors"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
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
}

func NewRequestService(repo repository.RequestRepository, paymentsRepo repository.PaymentRepository, apptRepo repository.AppointmentRepository) *RequestService {
	return &RequestService{repo: repo, paymentsRepo: paymentsRepo, apptRepo: apptRepo}
}

func (s *RequestService) CreateRequest(citizenID string, reqType string) (*domain.ServiceRequest, error) {
	if _, ok := FeeForRequestType(reqType); !ok {
		return nil, errors.New("unsupported request type")
	}

	req := &domain.ServiceRequest{
		ID:          uuid.NewString(),
		CitizenID:   citizenID,
		Type:        reqType,
		Status:      domain.RequestSubmitted,
		SubmittedAt: time.Now().UTC(),
	}

	if err := s.repo.Create(req); err != nil {
		return nil, err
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
			return nil, errors.New("approved request cannot be rejected")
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
		return &now, nil
	}

	return nil, nil
}
