package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type IntegrationEvent struct {
	EventID   string   `json:"eventId"`
	EventType string   `json:"eventType"`
	RequestID string   `json:"requestId"`
	CitizenID string   `json:"citizenId"`
	Amount    *float64 `json:"amount,omitempty"`
	Status    string   `json:"status,omitempty"`
}

func ReceiveMupEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var event IntegrationEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	// Logovanje event-a
	log.Printf("[ZZS] Primljen event: tip=%s, zahtev=%s, gradjanin=%s, timestamp=%v",
		event.EventType, event.RequestID, event.CitizenID, event.EventID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":  "received",
		"eventId": event.EventID,
	})
}

func IntegrationHealthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status":    "ok",
		"service":   "zzs-statistika",
		"timestamp": time.Now().UTC().String(),
	})
}
