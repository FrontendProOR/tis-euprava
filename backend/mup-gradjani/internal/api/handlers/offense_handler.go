package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/service"
)

type aggregateOffenseDTO struct {
	Kind          string `json:"kind"`
	OffenseType   string `json:"offenseType"`
	Region        string `json:"region"`
	Municipality  string `json:"municipality"`
	Count         int    `json:"count"`
	ReferenceDate string `json:"referenceDate"` // YYYY-MM-DD
}

type individualOffenseDTO struct {
	CitizenID     string  `json:"citizenId"`
	Kind          string  `json:"kind"`
	OffenseType   string  `json:"offenseType"`
	Region        string  `json:"region"`
	Municipality  string  `json:"municipality"`
	Description   string  `json:"description"`
	FineAmount    float64 `json:"fineAmount"`
	ReferenceDate string  `json:"referenceDate"` // YYYY-MM-DD
}

func parseOffenseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Now().UTC()
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t
	}
	return time.Now().UTC()
}

// Offenses handles /api/offenses: officer lists (GET) and records individual offenses (POST).
func Offenses(svc *service.OffenseService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(AuthHeaderRole) != "MUP_OFFICER" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		switch r.Method {
		case http.MethodPost:
			var dto individualOffenseDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			kind := domain.OffenseKind(strings.ToUpper(strings.TrimSpace(dto.Kind)))
			offense, err := svc.AddIndividual(dto.CitizenID, kind, dto.OffenseType, dto.Region, dto.Municipality, dto.Description, dto.FineAmount, parseOffenseDate(dto.ReferenceDate))
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusCreated, offense)

		case http.MethodGet:
			citizenID := r.URL.Query().Get("citizenId")
			var list []domain.CitizenOffense
			var err error
			if citizenID != "" {
				list, err = svc.ListByCitizen(citizenID)
			} else {
				list, err = svc.ListAll()
			}
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, list)

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

// OffenseAggregate handles POST /api/offenses/aggregate (officer manual aggregate entry).
func OffenseAggregate(svc *service.OffenseService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if r.Header.Get(AuthHeaderRole) != "MUP_OFFICER" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		var dto aggregateOffenseDTO
		if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}
		kind := domain.OffenseKind(strings.ToUpper(strings.TrimSpace(dto.Kind)))
		if err := svc.AddAggregate(kind, dto.OffenseType, dto.Region, dto.Municipality, dto.Count, parseOffenseDate(dto.ReferenceDate)); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
	}
}

// OffensesMine handles GET /api/offenses/mine (citizen views own offenses).
func OffensesMine(svc *service.OffenseService, citizenSvc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		citizen, err := citizenSvc.GetByUserID(r.Header.Get(AuthHeaderUserID))
		if err != nil {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		list, err := svc.ListByCitizen(citizen.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

// OffenseByID handles POST /api/offenses/{id}/pay (citizen pays a fine).
func OffenseByID(svc *service.OffenseService, citizenSvc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/offenses/"), "/")
		parts := strings.Split(path, "/")

		if len(parts) == 2 && parts[1] == "pay" {
			if r.Method != http.MethodPost {
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}
			citizen, err := citizenSvc.GetByUserID(r.Header.Get(AuthHeaderUserID))
			if err != nil {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}
			offense, err := svc.PayOffense(parts[0], citizen.ID)
			if err != nil {
				if errors.Is(err, service.ErrOffenseNotFound) {
					writeError(w, http.StatusNotFound, err.Error())
					return
				}
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, offense)
			return
		}

		writeError(w, http.StatusNotFound, "not found")
	}
}
