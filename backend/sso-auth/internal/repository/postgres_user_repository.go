package repository

import (
	"database/sql"

	"tis-euprava/sso-auth/internal/domain"
)

type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) ExistsByUsername(username string) (bool, error) {
	row := r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE username=$1)`, username)
	var exists bool
	if err := row.Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *PostgresUserRepository) ExistsByEmail(email string) (bool, error) {
	row := r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE email=$1)`, email)
	var exists bool
	if err := row.Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (r *PostgresUserRepository) Create(user *domain.User) error {
	_, err := r.db.Exec(`
		INSERT INTO users (id, email, username, password_hash, first_name, last_name, role, active, email_verified)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
	`, user.ID, user.Email, user.Username, user.PasswordHash, user.FirstName, user.LastName, string(user.Role), user.Active, user.EmailVerified)
	return err
}

func (r *PostgresUserRepository) FindByUsername(username string) (*domain.User, error) {
	var u domain.User
	query := `
		SELECT id, email, username, password_hash, first_name, last_name, role, active, email_verified, created_at
		FROM users WHERE username = $1
	`
	err := r.db.QueryRow(query, username).Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.Role, &u.Active, &u.EmailVerified, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresUserRepository) FindByEmail(email string) (*domain.User, error) {
	var u domain.User
	query := `
		SELECT id, email, username, password_hash, first_name, last_name, role, active, email_verified, created_at
		FROM users WHERE email = $1
	`
	err := r.db.QueryRow(query, email).Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.Role, &u.Active, &u.EmailVerified, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresUserRepository) FindByID(id string) (*domain.User, error) {
	var u domain.User
	query := `
		SELECT id, email, username, password_hash, first_name, last_name, role, active, email_verified, created_at
		FROM users WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.Role, &u.Active, &u.EmailVerified, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *PostgresUserRepository) Update(user *domain.User) error {
	_, err := r.db.Exec(`
		UPDATE users 
		SET email_verified = $1
		WHERE id = $2
	`, user.EmailVerified, user.ID)
	return err
}
