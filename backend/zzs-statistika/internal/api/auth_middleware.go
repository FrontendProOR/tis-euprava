package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const (
	HeaderAuthUserID = "X-Auth-User-Id"
	HeaderAuthRole   = "X-Auth-Role"
)

type validateTokenResponse struct {
	Valid  bool           `json:"valid"`
	Claims map[string]any `json:"claims"`
}

type errorResponse struct {
	Error      string `json:"error"`
	StatusCode int    `json:"statusCode"`
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{
		Error:      message,
		StatusCode: status,
	})
}

func AuthMiddleware(ssoBaseURL string) func(http.Handler) http.Handler {
	baseURL := strings.TrimRight(strings.TrimSpace(ssoBaseURL), "/")
	httpClient := &http.Client{
		Timeout: 5 * time.Second,
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				writeJSONError(w, http.StatusUnauthorized, "missing authorization token")
				return
			}

			req, err := http.NewRequestWithContext(
				r.Context(),
				http.MethodGet,
				baseURL+"/auth/token/validate",
				nil,
			)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "cannot build validation request")
				return
			}

			req.Header.Set("Authorization", authHeader)

			resp, err := httpClient.Do(req)
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, "token validation failed")
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				writeJSONError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			var payload validateTokenResponse
			if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil || !payload.Valid {
				writeJSONError(w, http.StatusUnauthorized, "invalid token")
				return
			}

			if sub, ok := payload.Claims["sub"].(string); ok {
				r.Header.Set(HeaderAuthUserID, sub)
			}
			if role, ok := payload.Claims["role"].(string); ok {
				r.Header.Set(HeaderAuthRole, role)
			}

			next.ServeHTTP(w, r)
		})
	}
}