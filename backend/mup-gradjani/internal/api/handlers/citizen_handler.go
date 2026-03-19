package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/service"
)

type createCitizenDTO struct {
	UserID      string         `json:"userId,omitempty"`
	JMBG        string         `json:"jmbg"`
	FirstName   string         `json:"firstName"`
	LastName    string         `json:"lastName"`
	DateOfBirth string         `json:"dateOfBirth"` // YYYY-MM-DD
	Email       string         `json:"email,omitempty"`
	PhoneNumber string         `json:"phoneNumber,omitempty"`
	Address     domain.Address `json:"address"`
}

type profileCitizenDTO struct {
	UserID      string         `json:"userId"`
	FirstName   string         `json:"firstName"`
	LastName    string         `json:"lastName"`
	Email       string         `json:"email"`
	JMBG        string         `json:"jmbg"`
	DateOfBirth string         `json:"dateOfBirth"`
	PhoneNumber string         `json:"phoneNumber"`
	Address     domain.Address `json:"address"`
}

// /api/citizens -> GET(list), POST(create)
func Citizens(svc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		switch r.Method {
		case http.MethodPost:
			if role == "CITIZEN" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}
			var dto createCitizenDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			dob, err := time.Parse("2006-01-02", strings.TrimSpace(dto.DateOfBirth))
			if err != nil {
				writeError(w, http.StatusBadRequest, "dateOfBirth must be YYYY-MM-DD")
				return
			}

			cit := &domain.Citizen{
				UserID:      dto.UserID,
				JMBG:        dto.JMBG,
				FirstName:   dto.FirstName,
				LastName:    dto.LastName,
				DateOfBirth: dob,
				Email:       dto.Email,
				PhoneNumber: dto.PhoneNumber,
				Address:     dto.Address,
			}

			created, err := svc.Create(cit)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusCreated, created)
			return

		case http.MethodGet:
			if role == "CITIZEN" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}
			list, err := svc.List()
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, list)
			return

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	}
}

// /api/citizens/{id} -> GET, PUT
func CitizenByID(svc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/citizens/profile/") {
			userID := strings.TrimPrefix(r.URL.Path, "/api/citizens/profile/")
			authUserID := r.Header.Get(AuthHeaderUserID)
			role := r.Header.Get(AuthHeaderRole)
			if userID == "" || strings.Contains(userID, "/") {
				writeError(w, http.StatusBadRequest, "invalid user id")
				return
			}

			if role == "CITIZEN" && authUserID != userID {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			switch r.Method {
			case http.MethodGet:
				cit, err := svc.GetByUserID(userID)
				if err != nil {
					writeError(w, http.StatusNotFound, err.Error())
					return
				}
				writeJSON(w, http.StatusOK, cit)
			case http.MethodPut:
				var dto profileCitizenDTO
				if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
					writeError(w, http.StatusBadRequest, "invalid json")
					return
				}
				dob, err := time.Parse("2006-01-02", strings.TrimSpace(dto.DateOfBirth))
				if err != nil {
					writeError(w, http.StatusBadRequest, "dateOfBirth must be YYYY-MM-DD")
					return
				}
				updated, err := svc.UpsertProfile(&domain.Citizen{
					UserID:      userID,
					FirstName:   dto.FirstName,
					LastName:    dto.LastName,
					Email:       dto.Email,
					JMBG:        dto.JMBG,
					DateOfBirth: dob,
					PhoneNumber: dto.PhoneNumber,
					Address:     dto.Address,
				})
				if err != nil {
					if err == service.ErrCitizenDuplicate {
						writeError(w, http.StatusBadRequest, "jmbg already exists")
						return
					}
					writeError(w, http.StatusBadRequest, err.Error())
					return
				}
				writeJSON(w, http.StatusOK, updated)
			default:
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

		id := strings.TrimPrefix(r.URL.Path, "/api/citizens/")
		if id == "" || strings.Contains(id, "/") {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}

		switch r.Method {
		case http.MethodGet:
			cit, err := svc.GetByID(id)
			if err != nil {
				writeError(w, http.StatusNotFound, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, cit)

		case http.MethodPut:
			if r.Header.Get(AuthHeaderRole) == "CITIZEN" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}
			var dto createCitizenDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			// Get existing citizen
			cit, err := svc.GetByID(id)
			if err != nil {
				writeError(w, http.StatusNotFound, "citizen not found")
				return
			}

			// Update fields
			if dto.JMBG != "" {
				cit.JMBG = dto.JMBG
			}
			if dto.FirstName != "" {
				cit.FirstName = dto.FirstName
			}
			if dto.LastName != "" {
				cit.LastName = dto.LastName
			}
			if dto.DateOfBirth != "" {
				dob, err := time.Parse("2006-01-02", strings.TrimSpace(dto.DateOfBirth))
				if err != nil {
					writeError(w, http.StatusBadRequest, "dateOfBirth must be YYYY-MM-DD")
					return
				}
				cit.DateOfBirth = dob
			}
			if dto.Email != "" {
				cit.Email = dto.Email
			}
			if dto.PhoneNumber != "" {
				cit.PhoneNumber = dto.PhoneNumber
			}
			if dto.Address != (domain.Address{}) {
				cit.Address = dto.Address
			}

			updated, err := svc.Update(cit)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, updated)

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}
