package repository

import "tis-euprava/mup-gradjani/internal/domain"

type OffenseRepository interface {
	Create(o *domain.CitizenOffense) error
	ListAll() ([]domain.CitizenOffense, error)
	ListByCitizen(citizenID string) ([]domain.CitizenOffense, error)
	FindByID(id string) (*domain.CitizenOffense, error)
	MarkPaid(id, requestID string) error
}
