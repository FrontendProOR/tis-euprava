package domain

import "time"

type RequestStatus string

const (
	RequestSubmitted RequestStatus = "SUBMITTED"
	RequestInProcess RequestStatus = "IN_PROCESS"
	RequestApproved  RequestStatus = "APPROVED"
	RequestRejected  RequestStatus = "REJECTED"
)

// RequestTypeFinePayment is a special request type created when a citizen pays an
// offense fine. It bypasses the document fee map and the officer workflow.
const RequestTypeFinePayment = "PLACANJE_KAZNE"

type ServiceRequest struct {
	ID           string               `json:"id" db:"id"`
	CitizenID    string               `json:"citizen_id" db:"citizen_id"`
	FirstName    string               `json:"first_name" db:"first_name"`
	LastName     string               `json:"last_name" db:"last_name"`
	Type         string               `json:"type" db:"type"`
	Status       RequestStatus        `json:"status" db:"status"`
	SubmittedAt  time.Time            `json:"submitted_at" db:"submitted_at"`
	ProcessedAt  *time.Time           `json:"processed_at" db:"processed_at"`
	DocumentData *DocumentRequestData `json:"document_data" db:"document_data"`
}
