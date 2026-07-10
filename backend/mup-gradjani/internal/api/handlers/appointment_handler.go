package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"tis-euprava/mup-gradjani/internal/service"
)

type createAppointmentReq struct {
	CitizenID     string `json:"citizenId"`
	RequestID     string `json:"requestId"`
	DateTime      string `json:"dateTime"` // ISO
	PoliceStation string `json:"policeStation"`
}

type rescheduleAppointmentReq struct {
	DateTime      string `json:"dateTime"` // ISO
	PoliceStation string `json:"policeStation"`
}

func Appointments(svc *service.AppointmentService, citizenSvc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get(AuthHeaderUserID)
		role := r.Header.Get(AuthHeaderRole)
		switch r.Method {
		case http.MethodPost:
			var req createAppointmentReq
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			if role == "CITIZEN" {
				citizen, err := citizenSvc.EnsureByUserID(userID)
				if err != nil {
					writeError(w, http.StatusForbidden, "forbidden")
					return
				}
				req.CitizenID = citizen.ID
			}
			// try parsing ISO with timezone first, fallback to common layout without zone
			dt, err := time.Parse(time.RFC3339, req.DateTime)
			if err != nil {
				dt, err = time.Parse("2006-01-02T15:04:05", req.DateTime)
			}
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid dateTime")
				return
			}
			created, err := svc.Schedule(req.CitizenID, req.RequestID, req.PoliceStation, dt)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, created)
		case http.MethodGet:
			citizenID := r.URL.Query().Get("citizenId")
			if role == "CITIZEN" {
				citizen, err := citizenSvc.EnsureByUserID(userID)
				if err != nil {
					writeError(w, http.StatusForbidden, "forbidden")
					return
				}
				citizenID = citizen.ID
			}
			var list any
			var err error
			if citizenID == "" {
				list, err = svc.ListAll()
			} else {
				list, err = svc.ListByCitizen(citizenID)
			}
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, list)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func AppointmentByID(svc *service.AppointmentService, citizenSvc *service.CitizenService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// očekuje: /api/appointments/{id}
		id := strings.TrimPrefix(r.URL.Path, "/api/appointments/")
		id = strings.Trim(id, "/")

		if id == "" {
			writeError(w, http.StatusBadRequest, "missing id")
			return
		}

		userID := r.Header.Get(AuthHeaderUserID)
		role := r.Header.Get(AuthHeaderRole)

		switch r.Method {
		case http.MethodDelete:
			if role == "CITIZEN" {
				citizen, err := citizenSvc.EnsureByUserID(userID)
				if err != nil {
					writeError(w, http.StatusForbidden, "forbidden")
					return
				}

				appt, err := svc.ListByCitizen(citizen.ID)
				if err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}

				belongsToCitizen := false
				for _, a := range appt {
					if a.ID == id {
						belongsToCitizen = true
						break
					}
				}
				if !belongsToCitizen {
					writeError(w, http.StatusForbidden, "forbidden")
					return
				}
			}

			err := svc.Cancel(id)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					writeError(w, http.StatusNotFound, "appointment not found")
					return
				}
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return

		case http.MethodPatch:
			if !strings.HasSuffix(r.URL.Path, "/reschedule") {
				writeError(w, http.StatusNotFound, "not found")
				return
			}
			appointmentID := strings.TrimSuffix(id, "/reschedule")
			appointmentID = strings.Trim(appointmentID, "/")

			if role != "CITIZEN" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			citizen, err := citizenSvc.EnsureByUserID(userID)
			if err != nil {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			var req rescheduleAppointmentReq
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			dt, err := time.Parse(time.RFC3339, req.DateTime)
			if err != nil {
				dt, err = time.Parse("2006-01-02T15:04:05", req.DateTime)
			}
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid dateTime")
				return
			}

			updated, err := svc.Reschedule(appointmentID, citizen.ID, strings.TrimSpace(req.PoliceStation), dt)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, updated)
			return

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	})
}
