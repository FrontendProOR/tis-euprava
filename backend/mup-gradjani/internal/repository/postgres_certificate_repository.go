package repository

import (
	"database/sql"
	"errors"

	"tis-euprava/mup-gradjani/internal/domain"
)

type PostgresCertificateRepository struct {
	db *sql.DB
}

func NewPostgresCertificateRepository(db *sql.DB) *PostgresCertificateRepository {
	return &PostgresCertificateRepository{db: db}
}

// compile-time check
var _ CertificateRepository = (*PostgresCertificateRepository)(nil)

func (r *PostgresCertificateRepository) Create(c *domain.ElectronicCertificate) error {
	if c == nil {
		return errors.New("certificate is nil")
	}
	if c.ID == "" || c.RequestID == "" {
		return errors.New("certificate id/requestId is empty")
	}
	if len(c.PDF) == 0 {
		return errors.New("certificate pdf is empty")
	}

	_, err := r.db.Exec(`
		INSERT INTO certificates (id, request_id, issued_at, pdf)
		VALUES ($1,$2,$3,$4)
	`, c.ID, c.RequestID, c.IssuedAt, c.PDF)

	return err
}

func (r *PostgresCertificateRepository) FindByRequestID(requestID string) (*domain.ElectronicCertificate, error) {
	if requestID == "" {
		return nil, errors.New("requestID is empty")
	}

	var c domain.ElectronicCertificate
	err := r.db.QueryRow(`
		SELECT id, request_id, issued_at, pdf
		FROM certificates
		WHERE request_id = $1
	`, requestID).Scan(&c.ID, &c.RequestID, &c.IssuedAt, &c.PDF)

	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *PostgresCertificateRepository) ListByCitizenID(citizenID string) ([]*domain.ElectronicCertificate, error) {
	rows, err := r.db.Query(`
		SELECT c.id, c.request_id, c.issued_at
		FROM certificates c
		JOIN service_requests sr ON sr.id = c.request_id
		WHERE sr.citizen_id = $1
		ORDER BY c.issued_at DESC
	`, citizenID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*domain.ElectronicCertificate
	for rows.Next() {
		var c domain.ElectronicCertificate
		if err := rows.Scan(&c.ID, &c.RequestID, &c.IssuedAt); err != nil {
			return nil, err
		}
		list = append(list, &c)
	}
	return list, rows.Err()
}

func (r *PostgresCertificateRepository) ListAll() ([]*domain.ElectronicCertificate, error) {
	rows, err := r.db.Query(`
		SELECT id, request_id, issued_at
		FROM certificates
		ORDER BY issued_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*domain.ElectronicCertificate
	for rows.Next() {
		var c domain.ElectronicCertificate
		if err := rows.Scan(&c.ID, &c.RequestID, &c.IssuedAt); err != nil {
			return nil, err
		}
		list = append(list, &c)
	}
	return list, rows.Err()
}
