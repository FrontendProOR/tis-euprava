package handlers

import (
	"encoding/json"
	"net/http"
)

type refreshReq struct {
	RefreshToken string `json:"refreshToken"`
}

func Refresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req refreshReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}

	pair, err := Auth.Refresh(req.RefreshToken)
	if err != nil {
		status, msg := mapAuthError(err, http.StatusUnauthorized)
		writeError(w, status, msg)
		return
	}

	writeJSON(w, pair)
}

func ValidateToken(w http.ResponseWriter, r *http.Request) {
	claims, err := SSO.ValidateBearer(r.Header.Get("Authorization"))
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	writeJSON(w, map[string]any{
		"valid":  true,
		"claims": claims,
	})
}
