package repository

import (
	"database/sql"

	"tis-euprava/mup-gradjani/internal/domain"
)

// PostgresZZSReportRepository stores final analytical reports received from ZZS.
type PostgresZZSReportRepository struct {
	db *sql.DB
}

func NewPostgresZZSReportRepository(db *sql.DB) *PostgresZZSReportRepository {
	return &PostgresZZSReportRepository{db: db}
}

func (r *PostgresZZSReportRepository) Save(report *domain.ZZSReport) error {
	_, err := r.db.Exec(`
		INSERT INTO zzs_reports (id, report_id, title, type, content, received_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`,
		report.ID,
		report.ReportID,
		report.Title,
		report.Type,
		report.Content,
		report.ReceivedAt,
	)
	return err
}

func (r *PostgresZZSReportRepository) List() ([]domain.ZZSReport, error) {
	rows, err := r.db.Query(`
		SELECT id, report_id, title, type, content, received_at
		FROM zzs_reports
		ORDER BY received_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.ZZSReport, 0)
	for rows.Next() {
		var report domain.ZZSReport
		if err := rows.Scan(&report.ID, &report.ReportID, &report.Title, &report.Type, &report.Content, &report.ReceivedAt); err != nil {
			return nil, err
		}
		out = append(out, report)
	}
	return out, rows.Err()
}
