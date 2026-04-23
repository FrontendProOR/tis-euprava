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

var _ AnalyticsRepository = (*PostgresAnalyticsRepository)(nil)

func (r *PostgresAnalyticsRepository) GetOverview() (*domain.AnalyticsOverview, error) {
	row := r.db.QueryRow(`
		SELECT
			(SELECT COUNT(*) FROM citizens) AS citizens,
			(SELECT COUNT(*) FROM service_requests) AS requests,
			(SELECT COUNT(*) FROM appointments) AS appointments,
			(SELECT COUNT(*) FROM payments) AS payments,
			(SELECT COUNT(*) FROM certificates) AS certificates,
			(SELECT COUNT(*) FROM service_requests WHERE status = 'APPROVED') AS approved_requests,
			(SELECT COUNT(*) FROM service_requests WHERE status = 'SUBMITTED') AS submitted_requests,
			(SELECT COUNT(*) FROM service_requests WHERE status IN ('IN_PROCESS', 'IN_PROGRESS')) AS in_process_requests,
			(SELECT COUNT(*) FROM service_requests WHERE status = 'REJECTED') AS rejected_requests
	`)

	var overview domain.AnalyticsOverview
	if err := row.Scan(
		&overview.Citizens,
		&overview.Requests,
		&overview.Appointments,
		&overview.Payments,
		&overview.Certificates,
		&overview.ApprovedRequests,
		&overview.SubmittedRequests,
		&overview.InProcessRequests,
		&overview.RejectedRequests,
	); err != nil {
		return nil, err
	}

	return &overview, nil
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

	list := make([]domain.RequestsByType, 0)
	for rows.Next() {
		var item domain.RequestsByType
		if err := rows.Scan(&item.Type, &item.Count); err != nil {
			return nil, err
		}
		list = append(list, item)
	}

	return list, rows.Err()
}

func (r *PostgresAnalyticsRepository) CreateAnalyticsRun(run *domain.AnalyticsRun) error {
	_, err := r.db.Exec(`
		INSERT INTO analytics_runs (id, source_type, source_id, executed_by, executed_at, status)
		VALUES ($1,$2,$3,$4,$5,$6)
	`,
		run.ID,
		run.SourceType,
		run.SourceID,
		run.ExecutedBy,
		run.ExecutedAt,
		run.Status,
	)
	return err
}

func (r *PostgresAnalyticsRepository) UpdateAnalyticsRun(run *domain.AnalyticsRun) error {
	_, err := r.db.Exec(`
		UPDATE analytics_runs
		SET source_type = $1,
		    source_id = $2,
		    executed_by = $3,
		    executed_at = $4,
		    status = $5
		WHERE id = $6
	`,
		run.SourceType,
		run.SourceID,
		run.ExecutedBy,
		run.ExecutedAt,
		run.Status,
		run.ID,
	)
	return err
}

func (r *PostgresAnalyticsRepository) FindAnalyticsRunByID(id string) (*domain.AnalyticsRun, error) {
	var run domain.AnalyticsRun

	err := r.db.QueryRow(`
		SELECT id, source_type, source_id, executed_by, executed_at, status
		FROM analytics_runs
		WHERE id = $1
	`, id).Scan(
		&run.ID,
		&run.SourceType,
		&run.SourceID,
		&run.ExecutedBy,
		&run.ExecutedAt,
		&run.Status,
	)
	if err != nil {
		return nil, err
	}

	return &run, nil
}

func (r *PostgresAnalyticsRepository) ListAnalyticsRuns() ([]domain.AnalyticsRun, error) {
	rows, err := r.db.Query(`
		SELECT id, source_type, source_id, executed_by, executed_at, status
		FROM analytics_runs
		ORDER BY executed_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.AnalyticsRun
	for rows.Next() {
		var run domain.AnalyticsRun
		if err := rows.Scan(
			&run.ID,
			&run.SourceType,
			&run.SourceID,
			&run.ExecutedBy,
			&run.ExecutedAt,
			&run.Status,
		); err != nil {
			return nil, err
		}
		list = append(list, run)
	}

	return list, rows.Err()
}

func (r *PostgresAnalyticsRepository) SaveAggregationResults(results []domain.AggregationResult) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, result := range results {
		if _, err := tx.Exec(`
			INSERT INTO aggregation_results (id, analytics_run_id, metric_name, metric_value, created_at)
			VALUES ($1,$2,$3,$4,$5)
		`,
			result.ID,
			result.AnalyticsRunID,
			result.MetricName,
			result.MetricValue,
			result.CreatedAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresAnalyticsRepository) ListAggregationResultsByRunID(runID string) ([]domain.AggregationResult, error) {
	rows, err := r.db.Query(`
		SELECT id, analytics_run_id, metric_name, metric_value, created_at
		FROM aggregation_results
		WHERE analytics_run_id = $1
		ORDER BY created_at ASC
	`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.AggregationResult
	for rows.Next() {
		var result domain.AggregationResult
		if err := rows.Scan(
			&result.ID,
			&result.AnalyticsRunID,
			&result.MetricName,
			&result.MetricValue,
			&result.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, result)
	}

	return list, rows.Err()
}

func (r *PostgresAnalyticsRepository) CreateReport(report *domain.Report) error {
	_, err := r.db.Exec(`
		INSERT INTO reports (id, title, type, source_id, content, generated_by, generated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`,
		report.ID,
		report.Title,
		report.Type,
		report.SourceID,
		report.Content,
		report.GeneratedBy,
		report.GeneratedAt,
	)
	return err
}

func (r *PostgresAnalyticsRepository) FindReportByID(id string) (*domain.Report, error) {
	var report domain.Report

	err := r.db.QueryRow(`
		SELECT id, title, type, source_id, content, generated_by, generated_at
		FROM reports
		WHERE id = $1
	`, id).Scan(
		&report.ID,
		&report.Title,
		&report.Type,
		&report.SourceID,
		&report.Content,
		&report.GeneratedBy,
		&report.GeneratedAt,
	)
	if err != nil {
		return nil, err
	}

	return &report, nil
}

func (r *PostgresAnalyticsRepository) ListReports() ([]domain.Report, error) {
	rows, err := r.db.Query(`
		SELECT id, title, type, source_id, content, generated_by, generated_at
		FROM reports
		ORDER BY generated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Report
	for rows.Next() {
		var report domain.Report
		if err := rows.Scan(
			&report.ID,
			&report.Title,
			&report.Type,
			&report.SourceID,
			&report.Content,
			&report.GeneratedBy,
			&report.GeneratedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, report)
	}

	return list, rows.Err()
}

func (r *PostgresAnalyticsRepository) CreateReportDispatch(dispatch *domain.ReportDispatch) error {
	_, err := r.db.Exec(`
		INSERT INTO report_dispatches (id, report_id, target, status, dispatched_at)
		VALUES ($1,$2,$3,$4,$5)
	`,
		dispatch.ID,
		dispatch.ReportID,
		dispatch.Target,
		dispatch.Status,
		dispatch.DispatchedAt,
	)
	return err
}

func (r *PostgresAnalyticsRepository) UpdateReportDispatch(dispatch *domain.ReportDispatch) error {
	_, err := r.db.Exec(`
		UPDATE report_dispatches
		SET status = $1,
		    dispatched_at = $2
		WHERE id = $3
	`,
		dispatch.Status,
		dispatch.DispatchedAt,
		dispatch.ID,
	)
	return err
}

func (r *PostgresAnalyticsRepository) ListReportDispatches(reportID string) ([]domain.ReportDispatch, error) {
	rows, err := r.db.Query(`
		SELECT id, report_id, target, status, dispatched_at
		FROM report_dispatches
		WHERE report_id = $1
		ORDER BY dispatched_at DESC NULLS LAST
	`, reportID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.ReportDispatch
	for rows.Next() {
		var dispatch domain.ReportDispatch
		if err := rows.Scan(
			&dispatch.ID,
			&dispatch.ReportID,
			&dispatch.Target,
			&dispatch.Status,
			&dispatch.DispatchedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, dispatch)
	}

	return list, rows.Err()
}