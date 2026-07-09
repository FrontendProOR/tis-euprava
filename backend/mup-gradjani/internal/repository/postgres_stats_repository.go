package repository

import (
	"database/sql"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"

	"github.com/google/uuid"
)

// PostgresStatsRepository exposes aggregated, non-personal MUP data for the ZZS service.
type PostgresStatsRepository struct {
	db *sql.DB
}

func NewPostgresStatsRepository(db *sql.DB) *PostgresStatsRepository {
	return &PostgresStatsRepository{db: db}
}

// AddViolation appends a manually-entered aggregate traffic-violation record (officer entry).
func (r *PostgresStatsRepository) AddViolation(violationType, region, municipality string, count int, refDate time.Time) error {
	_, err := r.db.Exec(`
		INSERT INTO mup_traffic_violations (id, violation_type, region, municipality, count, reference_date)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, uuid.NewString(), violationType, region, municipality, count, refDate)
	return err
}

// AddCrime appends a manually-entered aggregate crime record (officer entry).
func (r *PostgresStatsRepository) AddCrime(crimeType, region, municipality string, count int, refDate time.Time) error {
	_, err := r.db.Exec(`
		INSERT INTO mup_crime_records (id, crime_type, region, municipality, count, reference_date)
		VALUES ($1,$2,$3,$4,$5,$6)
	`, uuid.NewString(), crimeType, region, municipality, count, refDate)
	return err
}

// AggregateViolations groups traffic violations by type/region/municipality within the period.
// It unions the aggregate table with individual per-citizen offenses so both feed statistics.
func (r *PostgresStatsRepository) AggregateViolations(from, to time.Time) ([]domain.ViolationAggregate, error) {
	rows, err := r.db.Query(`
		SELECT offense_type, region, COALESCE(municipality, ''), SUM(cnt), MAX(ref_date)
		FROM (
			SELECT violation_type AS offense_type, region, municipality, count AS cnt, reference_date AS ref_date
			FROM mup_traffic_violations
			WHERE reference_date BETWEEN $1 AND $2
			UNION ALL
			SELECT offense_type, region, municipality, 1 AS cnt, reference_date AS ref_date
			FROM mup_citizen_offenses
			WHERE kind = 'VIOLATION' AND reference_date BETWEEN $1 AND $2
		) t
		GROUP BY offense_type, region, municipality
		ORDER BY SUM(cnt) DESC
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.ViolationAggregate, 0)
	for rows.Next() {
		var a domain.ViolationAggregate
		if err := rows.Scan(&a.ViolationType, &a.Region, &a.Municipality, &a.Count, &a.ReferenceDate); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AggregateCrime groups crime records by type/region/municipality within the period,
// unioning the aggregate table with individual per-citizen crime offenses.
func (r *PostgresStatsRepository) AggregateCrime(from, to time.Time) ([]domain.CrimeAggregate, error) {
	rows, err := r.db.Query(`
		SELECT offense_type, region, COALESCE(municipality, ''), SUM(cnt), MAX(ref_date)
		FROM (
			SELECT crime_type AS offense_type, region, municipality, count AS cnt, reference_date AS ref_date
			FROM mup_crime_records
			WHERE reference_date BETWEEN $1 AND $2
			UNION ALL
			SELECT offense_type, region, municipality, 1 AS cnt, reference_date AS ref_date
			FROM mup_citizen_offenses
			WHERE kind = 'CRIME' AND reference_date BETWEEN $1 AND $2
		) t
		GROUP BY offense_type, region, municipality
		ORDER BY SUM(cnt) DESC
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.CrimeAggregate, 0)
	for rows.Next() {
		var a domain.CrimeAggregate
		if err := rows.Scan(&a.CrimeType, &a.Region, &a.Municipality, &a.Count, &a.ReferenceDate); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AggregateResidence derives residence statistics from the real citizens registry,
// grouped by city (region) and municipality. This is a genuine MUP-owned data source.
func (r *PostgresStatsRepository) AggregateResidence() ([]domain.ResidenceAggregate, error) {
	rows, err := r.db.Query(`
		SELECT COALESCE(NULLIF(city, ''), 'Nepoznato'), COALESCE(municipality, ''), COUNT(*)
		FROM citizens
		GROUP BY city, municipality
		ORDER BY COUNT(*) DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	now := time.Now().UTC()
	out := make([]domain.ResidenceAggregate, 0)
	for rows.Next() {
		var a domain.ResidenceAggregate
		if err := rows.Scan(&a.Region, &a.Municipality, &a.Population); err != nil {
			return nil, err
		}
		a.ReferenceDate = now
		out = append(out, a)
	}
	return out, rows.Err()
}
