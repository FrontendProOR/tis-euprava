package repository

import (
	"database/sql"

	"github.com/google/uuid"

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
		SELECT c.id, c.user_id,
		       COALESCE(c.jmbg, ''),
		       COALESCE(u.first_name, ''),
		       COALESCE(u.last_name, ''),
		       COALESCE(c.date_of_birth, DATE '0001-01-01'),
		       COALESCE(u.email, ''),
		       COALESCE(c.phone_number, ''),
		       COALESCE(c.street, ''),
		       COALESCE(c.number, ''),
		       COALESCE(c.city, ''),
		       COALESCE(c.postal_code, ''),
		       COALESCE(c.municipality, ''),
		       c.created_at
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
		SELECT c.id, c.user_id,
		       COALESCE(c.jmbg, ''),
		       COALESCE(u.first_name, ''),
		       COALESCE(u.last_name, ''),
		       COALESCE(c.date_of_birth, DATE '0001-01-01'),
		       COALESCE(u.email, ''),
		       COALESCE(c.phone_number, ''),
		       COALESCE(c.street, ''),
		       COALESCE(c.number, ''),
		       COALESCE(c.city, ''),
		       COALESCE(c.postal_code, ''),
		       COALESCE(c.municipality, ''),
		       c.created_at
		FROM citizens c
		JOIN users u ON u.id = c.user_id
		WHERE c.user_id = $1
		ORDER BY
			CASE WHEN NULLIF(c.jmbg, '') IS NOT NULL THEN 1 ELSE 0 END DESC,
			CASE WHEN c.date_of_birth IS NOT NULL THEN 1 ELSE 0 END DESC,
			CASE WHEN NULLIF(c.city, '') IS NOT NULL THEN 1 ELSE 0 END DESC,
			c.created_at DESC
		LIMIT 1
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

func (r *PostgresCitizenRepository) EnsureByUserID(userID string) (*domain.Citizen, error) {
	if userID == "" {
		return nil, sql.ErrNoRows
	}

	var citizenID string
	err := r.db.QueryRow(`
		SELECT id
		FROM citizens
		WHERE user_id = $1
		ORDER BY
			CASE WHEN NULLIF(jmbg, '') IS NOT NULL THEN 1 ELSE 0 END DESC,
			CASE WHEN date_of_birth IS NOT NULL THEN 1 ELSE 0 END DESC,
			CASE WHEN NULLIF(city, '') IS NOT NULL THEN 1 ELSE 0 END DESC,
			created_at DESC
		LIMIT 1
	`, userID).Scan(&citizenID)
	if err == nil {
		return &domain.Citizen{ID: citizenID, UserID: userID}, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}

	_, err = r.db.Exec(`
		INSERT INTO citizens (id, user_id, created_at)
		SELECT $1, u.id, NOW()
		FROM users u
		WHERE u.id::text = $2
		  AND NOT EXISTS (SELECT 1 FROM citizens c WHERE c.user_id = u.id)
	`, uuid.NewString(), userID)
	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(`
		SELECT id
		FROM citizens
		WHERE user_id = $1
		ORDER BY
			CASE WHEN NULLIF(jmbg, '') IS NOT NULL THEN 1 ELSE 0 END DESC,
			CASE WHEN date_of_birth IS NOT NULL THEN 1 ELSE 0 END DESC,
			CASE WHEN NULLIF(city, '') IS NOT NULL THEN 1 ELSE 0 END DESC,
			created_at DESC
		LIMIT 1
	`, userID).Scan(&citizenID)
	if err != nil {
		return nil, err
	}

	return &domain.Citizen{ID: citizenID, UserID: userID}, nil
}

func (r *PostgresCitizenRepository) FindByJMBG(jmbg string) (*domain.Citizen, error) {
	var c domain.Citizen

	query := `SELECT c.id, c.user_id,
	          COALESCE(c.jmbg, ''),
	          COALESCE(u.first_name, ''),
	          COALESCE(u.last_name, ''),
	          COALESCE(c.date_of_birth, DATE '0001-01-01'),
	          COALESCE(u.email, ''),
	          COALESCE(c.phone_number, ''),
	          COALESCE(c.street, ''),
	          COALESCE(c.number, ''),
	          COALESCE(c.city, ''),
	          COALESCE(c.postal_code, ''),
	          COALESCE(c.municipality, ''),
	          c.created_at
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
		SELECT * FROM (
		SELECT c.id, c.user_id,
		       COALESCE(c.jmbg, ''),
		       COALESCE(u.first_name, ''),
		       COALESCE(u.last_name, ''),
		       COALESCE(c.date_of_birth, DATE '0001-01-01'),
		       COALESCE(u.email, ''),
		       COALESCE(c.phone_number, ''),
		       COALESCE(c.street, ''),
		       COALESCE(c.number, ''),
		       COALESCE(c.city, ''),
		       COALESCE(c.postal_code, ''),
		       COALESCE(c.municipality, ''),
		       c.created_at,
		       ROW_NUMBER() OVER (
				PARTITION BY c.user_id
				ORDER BY
					CASE WHEN NULLIF(c.jmbg, '') IS NOT NULL THEN 1 ELSE 0 END DESC,
					CASE WHEN c.date_of_birth IS NOT NULL THEN 1 ELSE 0 END DESC,
					CASE WHEN NULLIF(c.city, '') IS NOT NULL THEN 1 ELSE 0 END DESC,
					c.created_at DESC
			) AS row_rank
		FROM citizens c
		JOIN users u ON u.id = c.user_id
		) ranked_citizens
		WHERE row_rank = 1
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Citizen, 0)
	for rows.Next() {
		var c domain.Citizen
		var rowRank int
		if err := rows.Scan(&c.ID, &c.UserID, &c.JMBG, &c.FirstName, &c.LastName, &c.DateOfBirth, &c.Email, &c.PhoneNumber, &c.Address.Street, &c.Address.Number, &c.Address.City, &c.Address.PostalCode, &c.Address.Municipality, &c.CreatedAt, &rowRank); err != nil {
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
