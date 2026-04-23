package repository

import (
	"database/sql"

	"tis-euprava/zzs-statistika/internal/domain"
)

type PostgresViolationRepository struct {
	db *sql.DB
}

func NewPostgresViolationRepository(db *sql.DB) *PostgresViolationRepository {
	return &PostgresViolationRepository{db: db}
}

var _ ViolationRepository = (*PostgresViolationRepository)(nil)

func (r *PostgresViolationRepository) CreateImportBatch(batch *domain.MUPImportBatch) error {
	_, err := r.db.Exec(`
		INSERT INTO mup_import_batches (id, data_type, imported_by, imported_at, source)
		VALUES ($1,$2,$3,$4,$5)
	`,
		batch.ID,
		batch.DataType,
		batch.ImportedBy,
		batch.ImportedAt,
		batch.Source,
	)
	return err
}

func (r *PostgresViolationRepository) FindImportBatchByID(id string) (*domain.MUPImportBatch, error) {
	var batch domain.MUPImportBatch

	err := r.db.QueryRow(`
		SELECT id, data_type, imported_by, imported_at, source
		FROM mup_import_batches
		WHERE id = $1
	`, id).Scan(
		&batch.ID,
		&batch.DataType,
		&batch.ImportedBy,
		&batch.ImportedAt,
		&batch.Source,
	)
	if err != nil {
		return nil, err
	}

	return &batch, nil
}

func (r *PostgresViolationRepository) SaveViolations(records []domain.ViolationRecord) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, record := range records {
		if _, err := tx.Exec(`
			INSERT INTO traffic_violations
			(id, source_batch_id, violation_type, region, municipality, count, reference_date, imported_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		`,
			record.ID,
			record.SourceBatchID,
			record.ViolationType,
			record.Region,
			record.Municipality,
			record.Count,
			record.ReferenceDate,
			record.ImportedAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresViolationRepository) ListViolations() ([]domain.ViolationRecord, error) {
	rows, err := r.db.Query(`
		SELECT id, source_batch_id, violation_type, region, municipality, count, reference_date, imported_at
		FROM traffic_violations
		ORDER BY imported_at DESC, reference_date DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.ViolationRecord
	for rows.Next() {
		var record domain.ViolationRecord
		if err := rows.Scan(
			&record.ID,
			&record.SourceBatchID,
			&record.ViolationType,
			&record.Region,
			&record.Municipality,
			&record.Count,
			&record.ReferenceDate,
			&record.ImportedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, record)
	}

	return list, rows.Err()
}

func (r *PostgresViolationRepository) ListViolationsByBatchID(batchID string) ([]domain.ViolationRecord, error) {
	rows, err := r.db.Query(`
		SELECT id, source_batch_id, violation_type, region, municipality, count, reference_date, imported_at
		FROM traffic_violations
		WHERE source_batch_id = $1
		ORDER BY reference_date DESC
	`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.ViolationRecord
	for rows.Next() {
		var record domain.ViolationRecord
		if err := rows.Scan(
			&record.ID,
			&record.SourceBatchID,
			&record.ViolationType,
			&record.Region,
			&record.Municipality,
			&record.Count,
			&record.ReferenceDate,
			&record.ImportedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, record)
	}

	return list, rows.Err()
}

func (r *PostgresViolationRepository) SaveCrimeRecords(records []domain.CrimeRecord) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, record := range records {
		if _, err := tx.Exec(`
			INSERT INTO crime_records
			(id, source_batch_id, crime_type, region, municipality, count, reference_date, imported_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		`,
			record.ID,
			record.SourceBatchID,
			record.CrimeType,
			record.Region,
			record.Municipality,
			record.Count,
			record.ReferenceDate,
			record.ImportedAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresViolationRepository) ListCrimeRecords() ([]domain.CrimeRecord, error) {
	rows, err := r.db.Query(`
		SELECT id, source_batch_id, crime_type, region, municipality, count, reference_date, imported_at
		FROM crime_records
		ORDER BY imported_at DESC, reference_date DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.CrimeRecord
	for rows.Next() {
		var record domain.CrimeRecord
		if err := rows.Scan(
			&record.ID,
			&record.SourceBatchID,
			&record.CrimeType,
			&record.Region,
			&record.Municipality,
			&record.Count,
			&record.ReferenceDate,
			&record.ImportedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, record)
	}

	return list, rows.Err()
}

func (r *PostgresViolationRepository) ListCrimeRecordsByBatchID(batchID string) ([]domain.CrimeRecord, error) {
	rows, err := r.db.Query(`
		SELECT id, source_batch_id, crime_type, region, municipality, count, reference_date, imported_at
		FROM crime_records
		WHERE source_batch_id = $1
		ORDER BY reference_date DESC
	`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.CrimeRecord
	for rows.Next() {
		var record domain.CrimeRecord
		if err := rows.Scan(
			&record.ID,
			&record.SourceBatchID,
			&record.CrimeType,
			&record.Region,
			&record.Municipality,
			&record.Count,
			&record.ReferenceDate,
			&record.ImportedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, record)
	}

	return list, rows.Err()
}

func (r *PostgresViolationRepository) SaveResidenceStatistics(records []domain.ResidenceStatistic) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, record := range records {
		if _, err := tx.Exec(`
			INSERT INTO residence_statistics
			(id, source_batch_id, region, municipality, population, reference_date, imported_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
		`,
			record.ID,
			record.SourceBatchID,
			record.Region,
			record.Municipality,
			record.Population,
			record.ReferenceDate,
			record.ImportedAt,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *PostgresViolationRepository) ListResidenceStatistics() ([]domain.ResidenceStatistic, error) {
	rows, err := r.db.Query(`
		SELECT id, source_batch_id, region, municipality, population, reference_date, imported_at
		FROM residence_statistics
		ORDER BY imported_at DESC, reference_date DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.ResidenceStatistic
	for rows.Next() {
		var record domain.ResidenceStatistic
		if err := rows.Scan(
			&record.ID,
			&record.SourceBatchID,
			&record.Region,
			&record.Municipality,
			&record.Population,
			&record.ReferenceDate,
			&record.ImportedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, record)
	}

	return list, rows.Err()
}

func (r *PostgresViolationRepository) ListResidenceStatisticsByBatchID(batchID string) ([]domain.ResidenceStatistic, error) {
	rows, err := r.db.Query(`
		SELECT id, source_batch_id, region, municipality, population, reference_date, imported_at
		FROM residence_statistics
		WHERE source_batch_id = $1
		ORDER BY reference_date DESC
	`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.ResidenceStatistic
	for rows.Next() {
		var record domain.ResidenceStatistic
		if err := rows.Scan(
			&record.ID,
			&record.SourceBatchID,
			&record.Region,
			&record.Municipality,
			&record.Population,
			&record.ReferenceDate,
			&record.ImportedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, record)
	}

	return list, rows.Err()
}

func (r *PostgresViolationRepository) CreateTrafficSafetyStatistic(stat *domain.TrafficSafetyStatistic) error {
	_, err := r.db.Exec(`
		INSERT INTO traffic_safety_statistics
		(id, period_from, period_to, region, total_count, generated_at)
		VALUES ($1,$2,$3,$4,$5,$6)
	`,
		stat.ID,
		stat.PeriodFrom,
		stat.PeriodTo,
		stat.Region,
		stat.TotalCount,
		stat.GeneratedAt,
	)
	return err
}

func (r *PostgresViolationRepository) ListTrafficSafetyStatistics() ([]domain.TrafficSafetyStatistic, error) {
	rows, err := r.db.Query(`
		SELECT id, period_from, period_to, region, total_count, generated_at
		FROM traffic_safety_statistics
		ORDER BY generated_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.TrafficSafetyStatistic
	for rows.Next() {
		var stat domain.TrafficSafetyStatistic
		if err := rows.Scan(
			&stat.ID,
			&stat.PeriodFrom,
			&stat.PeriodTo,
			&stat.Region,
			&stat.TotalCount,
			&stat.GeneratedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, stat)
	}

	return list, rows.Err()
}