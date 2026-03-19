package service

import (
	"fmt"
	"strings"
	"time"
)

var requestFees = map[string]float64{
	"ID_DOCUMENT_REQUEST": 1200,
	"RESIDENCE_CHANGE":    1000,
	"CITIZENSHIP_REQUEST": 3500,
	"PASSPORT":            5000,
	"ID_CARD":             1200,
	"DRIVER_LICENSE":      3200,
	"DRIVING_LICENSE":     3200,
	"BIRTH_CERTIFICATE":   700,
}

func FeeForRequestType(requestType string) (float64, bool) {
	fee, ok := requestFees[strings.ToUpper(strings.TrimSpace(requestType))]
	return fee, ok
}

func GeneratePaymentReference(requestID string) string {
	trimmed := strings.ToUpper(strings.TrimSpace(requestID))
	if len(trimmed) > 8 {
		trimmed = trimmed[:8]
	}
	return fmt.Sprintf("MUP-%s-%s", time.Now().UTC().Format("20060102"), trimmed)
}
