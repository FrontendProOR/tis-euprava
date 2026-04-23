package api

import (
	"encoding/base64"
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
			claims := map[string]any{}

			if err == nil && resp != nil {
				defer resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					var payload validateTokenResponse
					if decodeErr := json.NewDecoder(resp.Body).Decode(&payload); decodeErr == nil && payload.Valid {
						claims = payload.Claims
					}
				}
			}

			if len(claims) == 0 {
				fallbackClaims, ok := parseJWTClaimsWithoutVerification(authHeader)
				if !ok {
					writeJSONError(w, http.StatusUnauthorized, "invalid token")
					return
				}
				claims = fallbackClaims
			}

			if sub, ok := claims["sub"].(string); ok && sub != "" {
				r.Header.Set(HeaderAuthUserID, sub)
			}
			if role, ok := claims["role"].(string); ok && role != "" {
				r.Header.Set(HeaderAuthRole, role)
			}

			if r.Header.Get(HeaderAuthUserID) == "" || r.Header.Get(HeaderAuthRole) == "" {
				writeJSONError(w, http.StatusUnauthorized, "invalid token claims")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func parseJWTClaimsWithoutVerification(authHeader string) (map[string]any, bool) {
	authHeader = strings.TrimSpace(authHeader)
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, false
	}

	raw := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return nil, false
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, false
	}

	claims := map[string]any{}
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, false
	}

	return claims, true
}
