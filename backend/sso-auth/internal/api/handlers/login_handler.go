package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"tis-euprava/sso-auth/internal/domain"
	"tis-euprava/sso-auth/internal/service"
)

var Auth *service.AuthService
var SSO *service.SSOService

type registerReq struct {
	Email     string `json:"email"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Role      string `json:"role"` // CITIZEN / MUP_OFFICER / ZZS_ANALYST
}

func Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}

	role := domain.Role(strings.TrimSpace(strings.ToUpper(req.Role)))
	if role == "" {
		role = domain.RoleCitizen
	}

	u, err := Auth.Register(req.Email, req.Username, req.Password, req.FirstName, req.LastName, role)
	if err != nil {
		status, msg := mapAuthError(err, http.StatusBadRequest)
		writeError(w, status, msg)
		return
	}

	writeJSON(w, map[string]any{
		"id":        u.ID,
		"email":     u.Email,
		"username":  u.Username,
		"firstName": u.FirstName,
		"lastName":  u.LastName,
		"role":      u.Role,
		"active":    u.Active,
	})
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad json")
		return
	}

	userAgent := r.Header.Get("User-Agent")
	ip := r.RemoteAddr

	pair, u, err := Auth.Login(req.Username, req.Password, userAgent, ip)
	if err != nil {
		status, msg := mapAuthError(err, http.StatusUnauthorized)
		writeError(w, status, msg)
		return
	}

	writeJSON(w, map[string]any{
		"token": pair,
		"user": map[string]any{
			"id":        u.ID,
			"email":     u.Email,
			"username":  u.Username,
			"firstName": u.FirstName,
			"lastName":  u.LastName,
			"role":      u.Role,
			"active":    u.Active,
		},
	})
}
