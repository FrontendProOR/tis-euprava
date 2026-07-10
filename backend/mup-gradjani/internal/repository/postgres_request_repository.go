package repository

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
)

type PostgresRequestRepository struct {
	db *sql.DB
}

func NewPostgresRequestRepository(db *sql.DB) *PostgresRequestRepository {
	return &PostgresRequestRepository{db: db}
}

// compile-time check
var _ RequestRepository = (*PostgresRequestRepository)(nil)

func (r *PostgresRequestRepository) Create(req *domain.ServiceRequest) error {
	query := `
		INSERT INTO service_requests
		(id, citizen_id, type, status, submitted_at, document_data)
		VALUES ($1,$2,$3,$4,$5,$6)
	`
	var documentData any = nil
	if req.DocumentData != nil {
		encoded, err := json.Marshal(req.DocumentData)
		if err != nil {
			return err
		}
		documentData = encoded
	}

	_, err := r.db.Exec(
		query,
		req.ID,
		req.CitizenID,
		req.Type,
		req.Status,
		req.SubmittedAt,
		documentData,
	)

	return err
}

func (r *PostgresRequestRepository) GetAll() ([]domain.ServiceRequest, error) {
	rows, err := r.db.Query(`
		SELECT sr.id, sr.citizen_id, COALESCE(c.first_name, u.first_name, ''), COALESCE(c.last_name, u.last_name, ''), sr.type, sr.status, sr.submitted_at, sr.processed_at, sr.document_data
		FROM service_requests sr
		LEFT JOIN citizens c ON sr.citizen_id = c.id
		LEFT JOIN users u ON c.user_id = u.id
		ORDER BY submitted_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.ServiceRequest
	for rows.Next() {
		req, err := scanServiceRequest(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *req)
	}

	return list, rows.Err()
}

func (r *PostgresRequestRepository) FindByID(id string) (*domain.ServiceRequest, error) {
	query := `
		SELECT sr.id, sr.citizen_id, COALESCE(c.first_name, u.first_name, ''), COALESCE(c.last_name, u.last_name, ''), sr.type, sr.status, sr.submitted_at, sr.processed_at, sr.document_data
		FROM service_requests sr
		LEFT JOIN citizens c ON sr.citizen_id = c.id
		LEFT JOIN users u ON c.user_id = u.id
		WHERE sr.id = $1
	`

	req, err := scanServiceRequest(r.db.QueryRow(query, id))
	if err != nil {
		return nil, err
	}

	return req, nil
}

func (r *PostgresRequestRepository) FindByCitizenID(citizenID string) ([]domain.ServiceRequest, error) {
	rows, err := r.db.Query(`
		SELECT sr.id, sr.citizen_id, COALESCE(c.first_name, u.first_name, ''), COALESCE(c.last_name, u.last_name, ''), sr.type, sr.status, sr.submitted_at, sr.processed_at, sr.document_data
		FROM service_requests sr
		LEFT JOIN citizens c ON sr.citizen_id = c.id
		LEFT JOIN users u ON c.user_id = u.id
		WHERE sr.citizen_id = $1
	`, citizenID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.ServiceRequest
	for rows.Next() {
		req, err := scanServiceRequest(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *req)
	}

	return list, rows.Err()
}

func scanServiceRequest(scanner interface{ Scan(dest ...any) error }) (*domain.ServiceRequest, error) {
	var req domain.ServiceRequest
	var documentData sql.NullString

	if err := scanner.Scan(
		&req.ID,
		&req.CitizenID,
		&req.FirstName,
		&req.LastName,
		&req.Type,
		&req.Status,
		&req.SubmittedAt,
		&req.ProcessedAt,
		&documentData,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, err
	}

	if documentData.Valid && documentData.String != "" {
		var doc domain.DocumentRequestData
		if err := json.Unmarshal([]byte(documentData.String), &doc); err != nil {
			return nil, err
		}
		req.DocumentData = &doc
	}

	return &req, nil
}

// UpdateStatus:
// - uvek update-uje status
// - processed_at se setuje SAMO za APPROVED/REJECTED, inače NULL
func (r *PostgresRequestRepository) UpdateStatus(id string, status domain.RequestStatus) error {
	var processedAt any = nil

	if status == domain.RequestApproved || status == domain.RequestRejected {
		processedAt = time.Now().UTC()
	}

	query := `
		UPDATE service_requests
		SET status = $1, processed_at = $2
		WHERE id = $3
	`

	res, err := r.db.Exec(query, status, processedAt, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *PostgresRequestRepository) Delete(id string) error {
	res, err := r.db.Exec(`DELETE FROM service_requests WHERE id = $1`, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
