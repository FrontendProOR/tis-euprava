package domain

import "time"

// Aggregated, non-personal statistics that MUP exposes to the ZZS service via API.
// These structs intentionally carry no citizen-identifying fields (no JMBG, no name),
// satisfying the "anonymized / aggregated" requirement (UC 6.1, 8, 9).

type ViolationAggregate struct {
	ViolationType string    `json:"violationType"`
	Region        string    `json:"region"`
	Municipality  string    `json:"municipality"`
	Count         int       `json:"count"`
	ReferenceDate time.Time `json:"referenceDate"`
}

type CrimeAggregate struct {
	CrimeType     string    `json:"crimeType"`
	Region        string    `json:"region"`
	Municipality  string    `json:"municipality"`
	Count         int       `json:"count"`
	ReferenceDate time.Time `json:"referenceDate"`
}

type ResidenceAggregate struct {
	Region        string    `json:"region"`
	Municipality  string    `json:"municipality"`
	Population    int       `json:"population"`
	ReferenceDate time.Time `json:"referenceDate"`
}
