package repository

import (
	"database/sql"

	"tis-euprava/mup-gradjani/internal/domain"
)

type PostgresAppointmentRepository struct{ db *sql.DB }

func NewPostgresAppointmentRepository(db *sql.DB) *PostgresAppointmentRepository {
	return &PostgresAppointmentRepository{db: db}
}

var _ AppointmentRepository = (*PostgresAppointmentRepository)(nil)

func (r *PostgresAppointmentRepository) Create(a *domain.Appointment) error {
	_, err := r.db.Exec(`INSERT INTO appointments (id, citizen_id, request_id, date_time, police_station, status) VALUES ($1,$2,$3,$4,$5,$6)`,
		a.ID, a.CitizenID, a.RequestID, a.DateTime, a.PoliceStation, a.Status,
	)
	return err
}

func (r *PostgresAppointmentRepository) ListAll() ([]domain.Appointment, error) {
	rows, err := r.db.Query(`SELECT id, citizen_id, request_id, date_time, police_station, status FROM appointments ORDER BY date_time DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Appointment
	for rows.Next() {
		var a domain.Appointment
		if err := rows.Scan(&a.ID, &a.CitizenID, &a.RequestID, &a.DateTime, &a.PoliceStation, &a.Status); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *PostgresAppointmentRepository) FindByCitizenID(citizenID string) ([]domain.Appointment, error) {
	rows, err := r.db.Query(`SELECT id, citizen_id, request_id, date_time, police_station, status FROM appointments WHERE citizen_id=$1 ORDER BY date_time DESC`, citizenID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Appointment
	for rows.Next() {
		var a domain.Appointment
		if err := rows.Scan(&a.ID, &a.CitizenID, &a.RequestID, &a.DateTime, &a.PoliceStation, &a.Status); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *PostgresAppointmentRepository) FindByRequestID(requestID string) (*domain.Appointment, error) {
	var a domain.Appointment
	err := r.db.QueryRow(`SELECT id, citizen_id, request_id, date_time, police_station, status FROM appointments WHERE request_id=$1`, requestID).
		Scan(&a.ID, &a.CitizenID, &a.RequestID, &a.DateTime, &a.PoliceStation, &a.Status)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *PostgresAppointmentRepository) FindByID(id string) (*domain.Appointment, error) {
	var a domain.Appointment
	err := r.db.QueryRow(`SELECT id, citizen_id, request_id, date_time, police_station, status FROM appointments WHERE id=$1`, id).
		Scan(&a.ID, &a.CitizenID, &a.RequestID, &a.DateTime, &a.PoliceStation, &a.Status)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *PostgresAppointmentRepository) Update(a *domain.Appointment) error {
	_, err := r.db.Exec(`UPDATE appointments SET date_time=$1, police_station=$2, status=$3 WHERE id=$4`, a.DateTime, a.PoliceStation, a.Status, a.ID)
	return err
}

func (r *PostgresAppointmentRepository) Delete(id string) error {
	res, err := r.db.Exec(`DELETE FROM appointments WHERE id=$1`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
