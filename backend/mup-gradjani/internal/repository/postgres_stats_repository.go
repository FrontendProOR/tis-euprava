package repository

import (
	"database/sql"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
)

// PostgresStatsRepository exposes aggregated, non-personal MUP data for the ZZS service.
type PostgresStatsRepository struct {
	db *sql.DB
}

func NewPostgresStatsRepository(db *sql.DB) *PostgresStatsRepository {
	return &PostgresStatsRepository{db: db}
}

// AggregateViolations groups raw MUP traffic violations by type/region/municipality
// within the requested period and sums the counts.
func (r *PostgresStatsRepository) AggregateViolations(from, to time.Time) ([]domain.ViolationAggregate, error) {
	rows, err := r.db.Query(`
		SELECT violation_type, region, COALESCE(municipality, ''), SUM(count), MAX(reference_date)
		FROM mup_traffic_violations
		WHERE reference_date BETWEEN $1 AND $2
		GROUP BY violation_type, region, municipality
		ORDER BY SUM(count) DESC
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

// AggregateCrime groups raw MUP crime records by type/region/municipality within the period.
func (r *PostgresStatsRepository) AggregateCrime(from, to time.Time) ([]domain.CrimeAggregate, error) {
	rows, err := r.db.Query(`
		SELECT crime_type, region, COALESCE(municipality, ''), SUM(count), MAX(reference_date)
		FROM mup_crime_records
		WHERE reference_date BETWEEN $1 AND $2
		GROUP BY crime_type, region, municipality
		ORDER BY SUM(count) DESC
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
