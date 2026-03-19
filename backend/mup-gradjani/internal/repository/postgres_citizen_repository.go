package repository

import (
	"database/sql"

	"tis-euprava/mup-gradjani/internal/domain"
)

type PostgresCitizenRepository struct {
	db *sql.DB
}

func NewPostgresCitizenRepository(db *sql.DB) *PostgresCitizenRepository {
	return &PostgresCitizenRepository{db: db}
}

func (r *PostgresCitizenRepository) Create(c *domain.Citizen) error {
	query := `
		INSERT INTO citizens
		(id, user_id, jmbg, date_of_birth, phone_number, street, number, city, postal_code, municipality, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	`

	_, err := r.db.Exec(
		query,
		c.ID,
		c.UserID,
		c.JMBG,
		c.DateOfBirth,
		c.PhoneNumber,
		c.Address.Street,
		c.Address.Number,
		c.Address.City,
		c.Address.PostalCode,
		c.Address.Municipality,
		c.CreatedAt,
	)

	return err
}

func (r *PostgresCitizenRepository) FindByID(id string) (*domain.Citizen, error) {
	var c domain.Citizen

	query := `
		SELECT c.id, c.user_id, c.jmbg, u.first_name, u.last_name, c.date_of_birth,
		       u.email, c.phone_number, c.street, c.number, c.city, c.postal_code, c.municipality, c.created_at
		FROM citizens c
		JOIN users u ON u.id = c.user_id
		WHERE c.id = $1
	`

	err := r.db.QueryRow(query, id).Scan(
		&c.ID,
		&c.UserID,
		&c.JMBG,
		&c.FirstName,
		&c.LastName,
		&c.DateOfBirth,
		&c.Email,
		&c.PhoneNumber,
		&c.Address.Street,
		&c.Address.Number,
		&c.Address.City,
		&c.Address.PostalCode,
		&c.Address.Municipality,
		&c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *PostgresCitizenRepository) FindByUserID(userID string) (*domain.Citizen, error) {
	var c domain.Citizen

	query := `
		SELECT c.id, c.user_id, c.jmbg, u.first_name, u.last_name, c.date_of_birth,
		       u.email, c.phone_number, c.street, c.number, c.city, c.postal_code, c.municipality, c.created_at
		FROM citizens c
		JOIN users u ON u.id = c.user_id
		WHERE c.user_id = $1
	`

	err := r.db.QueryRow(query, userID).Scan(
		&c.ID,
		&c.UserID,
		&c.JMBG,
		&c.FirstName,
		&c.LastName,
		&c.DateOfBirth,
		&c.Email,
		&c.PhoneNumber,
		&c.Address.Street,
		&c.Address.Number,
		&c.Address.City,
		&c.Address.PostalCode,
		&c.Address.Municipality,
		&c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *PostgresCitizenRepository) FindByJMBG(jmbg string) (*domain.Citizen, error) {
	var c domain.Citizen

	query := `SELECT c.id, c.user_id, c.jmbg, u.first_name, u.last_name, c.date_of_birth,
	          u.email, c.phone_number, c.street, c.number, c.city, c.postal_code, c.municipality, c.created_at
	          FROM citizens c
	          JOIN users u ON u.id = c.user_id
	          WHERE c.jmbg = $1`

	err := r.db.QueryRow(query, jmbg).Scan(
		&c.ID,
		&c.UserID,
		&c.JMBG,
		&c.FirstName,
		&c.LastName,
		&c.DateOfBirth,
		&c.Email,
		&c.PhoneNumber,
		&c.Address.Street,
		&c.Address.Number,
		&c.Address.City,
		&c.Address.PostalCode,
		&c.Address.Municipality,
		&c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *PostgresCitizenRepository) List() ([]domain.Citizen, error) {
	rows, err := r.db.Query(`
		SELECT c.id, c.user_id, c.jmbg, u.first_name, u.last_name, c.date_of_birth, u.email,
		       c.phone_number, c.street, c.number, c.city, c.postal_code, c.municipality, c.created_at
		FROM citizens c
		JOIN users u ON u.id = c.user_id
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Citizen, 0)
	for rows.Next() {
		var c domain.Citizen
		if err := rows.Scan(&c.ID, &c.UserID, &c.JMBG, &c.FirstName, &c.LastName, &c.DateOfBirth, &c.Email, &c.PhoneNumber, &c.Address.Street, &c.Address.Number, &c.Address.City, &c.Address.PostalCode, &c.Address.Municipality, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *PostgresCitizenRepository) Update(c *domain.Citizen) error {
	query := `
		UPDATE citizens
		SET jmbg = $1,
		    date_of_birth = $2,
		    phone_number = $3,
		    street = $4,
		    number = $5,
		    city = $6,
		    postal_code = $7,
		    municipality = $8
		WHERE id = $9
	`

	_, err := r.db.Exec(
		query,
		c.JMBG,
		c.DateOfBirth,
		c.PhoneNumber,
		c.Address.Street,
		c.Address.Number,
		c.Address.City,
		c.Address.PostalCode,
		c.Address.Municipality,
		c.ID,
	)

	return err
}
