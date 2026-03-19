package repository

import (
	"database/sql"

	"tis-euprava/zzs-statistika/internal/domain"
)

type PostgresAnalyticsRepository struct {
	db *sql.DB
}

func NewPostgresAnalyticsRepository(db *sql.DB) *PostgresAnalyticsRepository {
	return &PostgresAnalyticsRepository{db: db}
}

func (r *PostgresAnalyticsRepository) GetOverview() (*domain.AnalyticsOverview, error) {
	overview := &domain.AnalyticsOverview{}

	queries := []struct {
		query string
		dest  *int
	}{
		{`SELECT COUNT(*) FROM citizens`, &overview.Citizens},
		{`SELECT COUNT(*) FROM service_requests`, &overview.Requests},
		{`SELECT COUNT(*) FROM appointments`, &overview.Appointments},
		{`SELECT COUNT(*) FROM payments`, &overview.Payments},
		{`SELECT COUNT(*) FROM certificates`, &overview.Certificates},
		{`SELECT COUNT(*) FROM service_requests WHERE status = 'APPROVED'`, &overview.ApprovedRequests},
		{`SELECT COUNT(*) FROM service_requests WHERE status = 'SUBMITTED'`, &overview.SubmittedRequests},
		{`SELECT COUNT(*) FROM service_requests WHERE status = 'IN_PROCESS'`, &overview.InProcessRequests},
		{`SELECT COUNT(*) FROM service_requests WHERE status = 'REJECTED'`, &overview.RejectedRequests},
	}

	for _, item := range queries {
		if err := r.db.QueryRow(item.query).Scan(item.dest); err != nil {
			return nil, err
		}
	}

	return overview, nil
}

func (r *PostgresAnalyticsRepository) GetRequestsByType() ([]domain.RequestsByType, error) {
	rows, err := r.db.Query(`
		SELECT type, COUNT(*) AS count
		FROM service_requests
		GROUP BY type
		ORDER BY count DESC, type ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]domain.RequestsByType, 0)
	for rows.Next() {
		var item domain.RequestsByType
		if err := rows.Scan(&item.Type, &item.Count); err != nil {
			return nil, err
		}
		results = append(results, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

func (r *PostgresAnalyticsRepository) GetViolationCountByType() ([]domain.AnalyticsResult, error) {
	rows, err := r.db.Query(`
		SELECT type, COUNT(*) as count
		FROM violations
		GROUP BY type
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.AnalyticsResult

	for rows.Next() {
		var res domain.AnalyticsResult
		if err := rows.Scan(&res.Type, &res.Count); err != nil {
			return nil, err
		}
		results = append(results, res)
	}

	return results, nil
}

func (r *PostgresAnalyticsRepository) GetSurveyParticipation() ([]domain.AnalyticsResult, error) {
	rows, err := r.db.Query(`
		SELECT survey_id, COUNT(*) as count
		FROM survey_responses
		GROUP BY survey_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.AnalyticsResult

	for rows.Next() {
		var res domain.AnalyticsResult
		if err := rows.Scan(&res.SurveyID, &res.Count); err != nil {
			return nil, err
		}
		results = append(results, res)
	}

	return results, nil
}
