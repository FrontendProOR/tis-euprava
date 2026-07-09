package domain

import "time"

// ZZSReport is a final analytical report that the ZZS service sends back to MUP (UC 7).
type ZZSReport struct {
	ID         string    `json:"id" db:"id"`
	ReportID   string    `json:"reportId" db:"report_id"`
	Title      string    `json:"title" db:"title"`
	Type       string    `json:"type" db:"type"`
	Content    string    `json:"content" db:"content"`
	ReceivedAt time.Time `json:"receivedAt" db:"received_at"`
}
