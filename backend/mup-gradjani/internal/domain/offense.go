package domain

import "time"

type OffenseKind string

const (
	OffenseViolation OffenseKind = "VIOLATION"
	OffenseCrime     OffenseKind = "CRIME"
)

type OffenseStatus string

const (
	OffenseUnpaid OffenseStatus = "UNPAID"
	OffensePaid   OffenseStatus = "PAID"
)

// CitizenOffense is an individual violation/crime committed by a specific citizen,
// recorded by a MUP officer. Payable ones (fine_amount > 0) can be paid through a request.
type CitizenOffense struct {
	ID            string        `json:"id" db:"id"`
	CitizenID     string        `json:"citizenId" db:"citizen_id"`
	Kind          OffenseKind   `json:"kind" db:"kind"`
	OffenseType   string        `json:"offenseType" db:"offense_type"`
	Region        string        `json:"region" db:"region"`
	Municipality  string        `json:"municipality" db:"municipality"`
	Description   string        `json:"description" db:"description"`
	FineAmount    float64       `json:"fineAmount" db:"fine_amount"`
	Status        OffenseStatus `json:"status" db:"status"`
	ReferenceDate time.Time     `json:"referenceDate" db:"reference_date"`
	RequestID     *string       `json:"requestId,omitempty" db:"request_id"`
	CreatedAt     time.Time     `json:"createdAt" db:"created_at"`
	// Enriched for listing (officer view): citizen name.
	FirstName string `json:"firstName,omitempty" db:"-"`
	LastName  string `json:"lastName,omitempty" db:"-"`
}
