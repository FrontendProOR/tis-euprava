package domain

import "time"

type EventType string

const (
	EventTypeRequestCreated   EventType = "REQUEST_CREATED"
	EventTypePaymentCompleted EventType = "PAYMENT_COMPLETED"
	EventTypeRequestApproved  EventType = "REQUEST_APPROVED"
	EventTypeRequestRejected  EventType = "REQUEST_REJECTED"
)

type IntegrationEvent struct {
	EventID   string    `json:"eventId"`
	EventType EventType `json:"eventType"`
	RequestID string    `json:"requestId"`
	CitizenID string    `json:"citizenId"`
	Amount    *float64  `json:"amount,omitempty"`
	Status    string    `json:"status,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}
