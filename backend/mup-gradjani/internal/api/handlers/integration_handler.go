package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"tis-euprava/mup-gradjani/internal/service"
)

// parsePeriod reads optional from/to query params (YYYY-MM-DD) and returns a
// sensible wide default when they are missing.
func parsePeriod(r *http.Request) (time.Time, time.Time) {
	from := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Now().UTC().AddDate(1, 0, 0)

	if v := r.URL.Query().Get("from"); v != "" {
		if parsed, err := time.Parse("2006-01-02", v); err == nil {
			from = parsed
		}
	}
	if v := r.URL.Query().Get("to"); v != "" {
		if parsed, err := time.Parse("2006-01-02", v); err == nil {
			to = parsed
		}
	}
	return from, to
}

func canReadIntegration(role string) bool {
	return role == "ZZS_ANALYST" || role == "MUP_OFFICER"
}

// IntegrationViolations exposes aggregated traffic-violation data to ZZS (UC 6.1).
func IntegrationViolations(svc *service.StatsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if !canReadIntegration(r.Header.Get(AuthHeaderRole)) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		from, to := parsePeriod(r)
		data, err := svc.Violations(from, to)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, data)
	}
}

// IntegrationCrime exposes aggregated crime data to ZZS (UC 8).
func IntegrationCrime(svc *service.StatsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if !canReadIntegration(r.Header.Get(AuthHeaderRole)) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		from, to := parsePeriod(r)
		data, err := svc.Crime(from, to)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, data)
	}
}

// IntegrationResidence exposes aggregated residence data derived from the citizen registry (UC 9).
func IntegrationResidence(svc *service.StatsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if !canReadIntegration(r.Header.Get(AuthHeaderRole)) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		data, err := svc.Residence()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, data)
	}
}

type receiveReportDTO struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Type    string `json:"type"`
	Content string `json:"content"`
}

// ListZZSReports lets a MUP officer view all reports received from ZZS.
func ListZZSReports(svc *service.ZZSReportService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if r.Header.Get(AuthHeaderRole) != "MUP_OFFICER" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		list, err := svc.List()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

// ReceiveZZSReport accepts a final report pushed by the ZZS service (UC 7).
func ReceiveZZSReport(svc *service.ZZSReportService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if !canReadIntegration(r.Header.Get(AuthHeaderRole)) {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		var dto receiveReportDTO
		if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}

		report, err := svc.Receive(dto.ID, dto.Title, dto.Type, dto.Content)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, report)
	}
}
