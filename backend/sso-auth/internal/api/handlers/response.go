package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"tis-euprava/sso-auth/internal/service"
)

type apiError struct {
	Error      string `json:"error"`
	StatusCode int    `json:"statusCode"`
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(apiError{Error: msg, StatusCode: status})
}

func mapAuthError(err error, fallback int) (int, string) {
	switch {
	case errors.Is(err, service.ErrBadCredentials):
		return http.StatusUnauthorized, err.Error()
	case errors.Is(err, service.ErrInvalidRefresh):
		return http.StatusUnauthorized, err.Error()
	case errors.Is(err, service.ErrUserInactive):
		return http.StatusForbidden, err.Error()
	case errors.Is(err, service.ErrEmailExists), errors.Is(err, service.ErrUsernameExists):
		return http.StatusConflict, err.Error()
	default:
		return fallback, err.Error()
	}
}
