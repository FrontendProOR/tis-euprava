package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"tis-euprava/zzs-statistika/internal/service"
)

// importPeriodDTO is the body used to trigger a pull of MUP data for a given period.
type importPeriodDTO struct {
	From string `json:"from"` // YYYY-MM-DD (optional)
	To   string `json:"to"`   // YYYY-MM-DD (optional)
}

type generateTrafficSafetyDTO struct {
	PeriodFrom string `json:"periodFrom"` // YYYY-MM-DD
	PeriodTo   string `json:"periodTo"`   // YYYY-MM-DD
}

// parseImportPeriod reads the optional {from,to} body, defaulting to a wide range.
func parseImportPeriod(r *http.Request) (time.Time, time.Time) {
	from := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Now().UTC().AddDate(1, 0, 0)

	var dto importPeriodDTO
	_ = json.NewDecoder(r.Body).Decode(&dto)

	if dto.From != "" {
		if parsed, err := time.Parse("2006-01-02", dto.From); err == nil {
			from = parsed
		}
	}
	if dto.To != "" {
		if parsed, err := time.Parse("2006-01-02", dto.To); err == nil {
			to = parsed
		}
	}
	return from, to
}

func Violations(svc *service.ViolationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		switch r.Method {
		case http.MethodPost:
			from, to := parseImportPeriod(r)
			batch, err := svc.ImportViolationsFromMUP(r.Header.Get("Authorization"), userID, from, to)
			if err != nil {
				writeError(w, http.StatusBadGateway, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, batch)

		case http.MethodGet:
			list, err := svc.ListViolations()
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

func Crime(svc *service.ViolationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		switch r.Method {
		case http.MethodPost:
			from, to := parseImportPeriod(r)
			batch, err := svc.ImportCrimeFromMUP(r.Header.Get("Authorization"), userID, from, to)
			if err != nil {
				writeError(w, http.StatusBadGateway, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, batch)

		case http.MethodGet:
			list, err := svc.ListCrimeRecords()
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

func Residence(svc *service.ViolationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		switch r.Method {
		case http.MethodPost:
			batch, err := svc.ImportResidenceFromMUP(r.Header.Get("Authorization"), userID)
			if err != nil {
				writeError(w, http.StatusBadGateway, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, batch)

		case http.MethodGet:
			list, err := svc.ListResidenceStatistics()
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

func TrafficSafety(svc *service.ViolationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		switch r.Method {
		case http.MethodPost:
			var dto generateTrafficSafetyDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			periodFrom, err := time.Parse("2006-01-02", dto.PeriodFrom)
			if err != nil {
				writeError(w, http.StatusBadRequest, "periodFrom must be YYYY-MM-DD")
				return
			}

			periodTo, err := time.Parse("2006-01-02", dto.PeriodTo)
			if err != nil {
				writeError(w, http.StatusBadRequest, "periodTo must be YYYY-MM-DD")
				return
			}

			stats, err := svc.GenerateTrafficSafetyStatistics(periodFrom, periodTo)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, stats)

		case http.MethodGet:
			list, err := svc.ListTrafficSafetyStatistics()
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