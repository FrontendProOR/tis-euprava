package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"tis-euprava/zzs-statistika/internal/domain"
	"tis-euprava/zzs-statistika/internal/service"
)

type runTrafficSafetyAnalyticsDTO struct {
	PeriodFrom string `json:"periodFrom"` // YYYY-MM-DD
	PeriodTo   string `json:"periodTo"`   // YYYY-MM-DD
}

type createReportDTO struct {
	Title    string `json:"title"`
	Type     string `json:"type"`
	SourceID string `json:"sourceId"`
}

func AnalyticsOverview(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		overview, err := svc.GetOverview()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, overview)
	}
}

func AnalyticsByType(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		rows, err := svc.GetRequestsByType()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, rows)
	}
}

func Analytics(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		list, err := svc.ListAnalyticsRuns()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, list)
	}
}

func AnalyticsByID(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		runID := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/analytics/"), "/")
		if runID == "" || strings.Contains(runID, "/") {
			writeError(w, http.StatusBadRequest, "invalid analytics id")
			return
		}

		run, results, err := svc.GetAnalyticsRunDetails(runID)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"run":     run,
			"results": results,
		})
	}
}

func RunSurveyAnalytics(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		// /api/analytics/surveys/{surveyId}/run
		path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/analytics/surveys/"), "/")
		parts := strings.Split(path, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] != "run" {
			writeError(w, http.StatusBadRequest, "invalid path")
			return
		}

		surveyID := parts[0]

		run, results, err := svc.RunSurveyAnalytics(surveyID, userID)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{
			"run":     run,
			"results": results,
		})
	}
}

func RunTrafficSafetyAnalytics(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		var dto runTrafficSafetyAnalyticsDTO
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

		run, results, err := svc.RunTrafficSafetyAnalytics(userID, periodFrom, periodTo)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{
			"run":     run,
			"results": results,
		})
	}
}

func RunCrimeAnalytics(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		run, results, err := svc.RunCrimeAnalytics(userID)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{
			"run":     run,
			"results": results,
		})
	}
}

func RunResidenceAnalytics(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		run, results, err := svc.RunResidenceAnalytics(userID)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusCreated, map[string]any{
			"run":     run,
			"results": results,
		})
	}
}

func Reports(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		switch r.Method {
		case http.MethodPost:
			var dto createReportDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			reportType := domain.ReportType(strings.TrimSpace(dto.Type))
			report, err := svc.GenerateReport(dto.Title, reportType, dto.SourceID, userID)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, report)

		case http.MethodGet:
			list, err := svc.ListReports()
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

func ReportByID(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/reports/"), "/")
		if path == "" {
			writeError(w, http.StatusBadRequest, "invalid report id")
			return
		}

		parts := strings.Split(path, "/")
		reportID := parts[0]

		if len(parts) == 1 {
			if r.Method != http.MethodGet {
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}

			report, err := svc.GetReportByID(reportID)
			if err != nil {
				writeError(w, http.StatusNotFound, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, report)
			return
		}

		if len(parts) == 2 && parts[1] == "send-to-mup" {
			if r.Method != http.MethodPost {
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}

			dispatch, err := svc.SendReportToMUP(reportID, r.Header.Get("Authorization"))
			if err != nil {
				writeError(w, http.StatusBadGateway, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, dispatch)
			return
		}

		writeError(w, http.StatusNotFound, "not found")
	}
}

func Dashboard(svc *service.AnalyticsService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		view, err := svc.BuildDashboard()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, view)
	}
}
