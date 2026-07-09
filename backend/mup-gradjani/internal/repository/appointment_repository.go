package repository

import "tis-euprava/mup-gradjani/internal/domain"

type AppointmentRepository interface {
	Create(a *domain.Appointment) error
	ListAll() ([]domain.Appointment, error)
	FindByCitizenID(citizenID string) ([]domain.Appointment, error)
	FindByRequestID(requestID string) (*domain.Appointment, error)
	FindByID(id string) (*domain.Appointment, error)
	Update(a *domain.Appointment) error
	Delete(id string) error
}
