package handlers

import (
	"encoding/json"
	"net/http"
)

type apiError struct {
	Error      string `json:"error"`
	StatusCode int    `json:"statusCode"`
}

const (
	AuthHeaderUserID = "X-Auth-User-Id"
	AuthHeaderRole   = "X-Auth-Role"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, apiError{
		Error:      message,
		StatusCode: status,
	})
}