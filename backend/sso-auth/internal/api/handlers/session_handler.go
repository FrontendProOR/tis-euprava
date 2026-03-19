package handlers

import (
	"encoding/json"
	"net/http"
)

type logoutReq struct {
	RefreshToken string `json:"refreshToken"`
}

func Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req logoutReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}

	if err := Auth.Logout(req.RefreshToken); err != nil {
		status, msg := mapAuthError(err, http.StatusUnauthorized)
		writeError(w, status, msg)
		return
	}

	writeJSON(w, map[string]any{"ok": true})
}

func Me(w http.ResponseWriter, r *http.Request) {
	claims, err := SSO.ValidateBearer(r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid token")
		return
	}
	writeJSON(w, map[string]any{
		"id":       claims["sub"],
		"username": claims["usr"],
		"role":     claims["role"],
	})
}

func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"status": "ok"})
}

func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
