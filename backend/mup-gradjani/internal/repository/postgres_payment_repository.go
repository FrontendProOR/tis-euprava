package repository

import (
	"database/sql"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
)

type PostgresPaymentRepository struct{ db *sql.DB }

func NewPostgresPaymentRepository(db *sql.DB) *PostgresPaymentRepository {
	return &PostgresPaymentRepository{db: db}
}

var _ PaymentRepository = (*PostgresPaymentRepository)(nil)

func (r *PostgresPaymentRepository) Create(p *domain.Payment) error {
	q := `INSERT INTO payments (id, request_id, amount, reference, status, paid_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.Exec(q, p.ID, p.RequestID, p.Amount, p.Reference, p.Status, p.PaidAt)
	return err
}

func (r *PostgresPaymentRepository) FindByRequestID(requestID string) (*domain.Payment, error) {
	var p domain.Payment
	var paidAt sql.NullTime
	q := `SELECT id, request_id, amount, reference, status, paid_at FROM payments WHERE request_id=$1 ORDER BY paid_at DESC NULLS LAST LIMIT 1`
	err := r.db.QueryRow(q, requestID).Scan(&p.ID, &p.RequestID, &p.Amount, &p.Reference, &p.Status, &paidAt)
	if err != nil {
		return nil, err
	}
	if paidAt.Valid {
		t := paidAt.Time
		p.PaidAt = &t
	}
	// normalize if missing paid_at but status paid
	if p.Status == domain.PaymentPaid && p.PaidAt == nil {
		n := time.Now().UTC()
		p.PaidAt = &n
	}
	return &p, nil
}

func (r *PostgresPaymentRepository) ListByCitizenID(citizenID string) ([]*domain.Payment, error) {
	q := `SELECT p.id, p.request_id, p.amount, p.reference, p.status, p.paid_at
		FROM payments p
		JOIN service_requests sr ON sr.id = p.request_id
		WHERE sr.citizen_id = $1
		ORDER BY p.paid_at DESC NULLS LAST`
	rows, err := r.db.Query(q, citizenID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPayments(rows)
}

func (r *PostgresPaymentRepository) ListAll() ([]*domain.Payment, error) {
	q := `SELECT id, request_id, amount, reference, status, paid_at FROM payments ORDER BY paid_at DESC NULLS LAST`
	rows, err := r.db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPayments(rows)
}

func scanPayments(rows *sql.Rows) ([]*domain.Payment, error) {
	var list []*domain.Payment
	for rows.Next() {
		var p domain.Payment
		var paidAt sql.NullTime
		if err := rows.Scan(&p.ID, &p.RequestID, &p.Amount, &p.Reference, &p.Status, &paidAt); err != nil {
			return nil, err
		}
		if paidAt.Valid {
			t := paidAt.Time
			p.PaidAt = &t
		}
		list = append(list, &p)
	}
	return list, rows.Err()
}
