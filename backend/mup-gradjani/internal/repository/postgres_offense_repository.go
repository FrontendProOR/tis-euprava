package repository

import (
	"database/sql"

	"tis-euprava/mup-gradjani/internal/domain"
)

type PostgresOffenseRepository struct{ db *sql.DB }

func NewPostgresOffenseRepository(db *sql.DB) *PostgresOffenseRepository {
	return &PostgresOffenseRepository{db: db}
}

var _ OffenseRepository = (*PostgresOffenseRepository)(nil)

const offenseSelect = `
	SELECT o.id, o.citizen_id, o.kind, o.offense_type, COALESCE(o.region,''), COALESCE(o.municipality,''),
	       COALESCE(o.description,''), o.fine_amount, o.status, o.reference_date, o.request_id, o.created_at,
	       COALESCE(c.first_name, u.first_name, ''), COALESCE(c.last_name, u.last_name, '')
	FROM mup_citizen_offenses o
	LEFT JOIN citizens c ON o.citizen_id = c.id
	LEFT JOIN users u ON c.user_id = u.id
`

func scanOffense(scan func(dest ...any) error) (domain.CitizenOffense, error) {
	var o domain.CitizenOffense
	var requestID sql.NullString
	err := scan(
		&o.ID, &o.CitizenID, &o.Kind, &o.OffenseType, &o.Region, &o.Municipality,
		&o.Description, &o.FineAmount, &o.Status, &o.ReferenceDate, &requestID, &o.CreatedAt,
		&o.FirstName, &o.LastName,
	)
	if err != nil {
		return o, err
	}
	if requestID.Valid {
		v := requestID.String
		o.RequestID = &v
	}
	return o, nil
}

func (r *PostgresOffenseRepository) Create(o *domain.CitizenOffense) error {
	_, err := r.db.Exec(`
		INSERT INTO mup_citizen_offenses
		(id, citizen_id, kind, offense_type, region, municipality, description, fine_amount, status, reference_date, request_id, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
	`,
		o.ID, o.CitizenID, o.Kind, o.OffenseType, o.Region, o.Municipality,
		o.Description, o.FineAmount, o.Status, o.ReferenceDate, o.RequestID, o.CreatedAt,
	)
	return err
}

func (r *PostgresOffenseRepository) ListAll() ([]domain.CitizenOffense, error) {
	rows, err := r.db.Query(offenseSelect + ` ORDER BY o.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.CitizenOffense, 0)
	for rows.Next() {
		o, err := scanOffense(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *PostgresOffenseRepository) ListByCitizen(citizenID string) ([]domain.CitizenOffense, error) {
	rows, err := r.db.Query(offenseSelect+` WHERE o.citizen_id = $1 ORDER BY o.reference_date DESC`, citizenID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.CitizenOffense, 0)
	for rows.Next() {
		o, err := scanOffense(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func (r *PostgresOffenseRepository) FindByID(id string) (*domain.CitizenOffense, error) {
	o, err := scanOffense(r.db.QueryRow(offenseSelect+` WHERE o.id = $1`, id).Scan)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *PostgresOffenseRepository) MarkPaid(id, requestID string) error {
	_, err := r.db.Exec(`UPDATE mup_citizen_offenses SET status = 'PAID', request_id = $1 WHERE id = $2`, requestID, id)
	return err
}
