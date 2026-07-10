package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
	"tis-euprava/mup-gradjani/internal/service"
)

type createRequestDTO struct {
	CitizenID string `json:"citizenId"`
	Type      string `json:"type"`
	Reason    string `json:"reason,omitempty"`
	IsUrgent  bool   `json:"isUrgent,omitempty"`
}

type requestResponse struct {
	ID          string     `json:"id"`
	CitizenID   string     `json:"citizenId"`
	Type        string     `json:"type"`
	Status      string     `json:"status"`
	SubmittedAt time.Time  `json:"submittedAt"`
	ProcessedAt *time.Time `json:"processedAt,omitempty"`
}

// /api/requests  -> GET, POST
func Requests(svc *service.RequestService, citizenSvc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get(AuthHeaderUserID)
		role := r.Header.Get(AuthHeaderRole)

		switch r.Method {

		case http.MethodPost:
			var dto createRequestDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			if role == "CITIZEN" {
				citizen, err := citizenSvc.EnsureByUserID(userID)
				if err != nil {
					if err == service.ErrCitizenNotFound {
						writeError(w, http.StatusForbidden, "forbidden: citizen profile not linked to user")
					} else {
						writeError(w, http.StatusInternalServerError, err.Error())
					}
					return
				}
				dto.CitizenID = citizen.ID
			}

			req, err := svc.CreateRequest(dto.CitizenID, dto.Type, &domain.DocumentRequestData{
				Reason:   strings.TrimSpace(dto.Reason),
				IsUrgent: dto.IsUrgent,
			})
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusCreated, req)
			return

		case http.MethodGet:
			var (
				list any
				err  error
			)
			if role == "CITIZEN" {
				citizen, citizenErr := citizenSvc.EnsureByUserID(userID)
				if citizenErr != nil {
					if citizenErr == service.ErrCitizenNotFound {
						writeError(w, http.StatusForbidden, "forbidden: citizen profile not linked to user")
					} else {
						writeError(w, http.StatusInternalServerError, citizenErr.Error())
					}
					return
				}
				list, err = svc.GetAllByCitizen(citizen.ID)
			} else {
				list, err = svc.GetAll()
			}
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, list)
			return

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

// /api/requests/{id} -> GET, DELETE
func RequestByID(svc *service.RequestService, citizenSvc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		id := strings.TrimPrefix(r.URL.Path, "/api/requests/")
		if id == "" || strings.Contains(id, "/") {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}

		req, err := svc.GetByID(id)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		if r.Header.Get(AuthHeaderRole) == "CITIZEN" {
			citizen, err := citizenSvc.EnsureByUserID(r.Header.Get(AuthHeaderUserID))
			if err != nil {
				if err == service.ErrCitizenNotFound {
					writeError(w, http.StatusForbidden, "forbidden")
				} else {
					writeError(w, http.StatusInternalServerError, err.Error())
				}
				return
			}
			if req.CitizenID != citizen.ID {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}
		}

		if r.Method == http.MethodDelete {
			if r.Header.Get(AuthHeaderRole) != "CITIZEN" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			if err := svc.DeleteRequest(id); err != nil {
				if err == service.ErrNotFound {
					writeError(w, http.StatusNotFound, err.Error())
				} else {
					writeError(w, http.StatusBadRequest, err.Error())
				}
				return
			}

			w.WriteHeader(http.StatusNoContent)
			return
		}

		writeJSON(w, http.StatusOK, req)
	}
}
