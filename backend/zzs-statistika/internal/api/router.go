package api

import (
	"net/http"

	"tis-euprava/zzs-statistika/internal/api/handlers"
	"tis-euprava/zzs-statistika/internal/service"
)

func RegisterRoutes(
	mux *http.ServeMux,
	ssoBaseURL string,
	surveySvc *service.SurveyService,
	violationSvc *service.ViolationService,
	analyticsSvc *service.AnalyticsService,
) {
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	auth := AuthMiddleware(ssoBaseURL)

	// Legacy analytics summary used by dashboard widgets.
	mux.Handle("/api/analytics/overview", handlers.AnalyticsOverview(analyticsSvc))
	mux.Handle("/api/analytics/by-type", handlers.AnalyticsByType(analyticsSvc))

	// Integration endpoints for MUP -> ZZS communication.
	mux.HandleFunc("/api/integration/mup-events", handlers.ReceiveMupEvent)
	mux.HandleFunc("/api/integration/health", handlers.IntegrationHealthHandler)

	// Survey endpoints
	mux.Handle("/api/surveys", auth(handlers.Surveys(surveySvc)))
	mux.Handle("/api/surveys/participated", auth(handlers.ParticipatedSurveys(surveySvc)))
	mux.Handle("/api/surveys/", auth(handlers.SurveyByID(surveySvc, analyticsSvc)))

	// Import / statistics endpoints
	mux.Handle("/api/violations", auth(handlers.Violations(violationSvc)))
	mux.Handle("/api/crime", auth(handlers.Crime(violationSvc)))
	mux.Handle("/api/residence", auth(handlers.Residence(violationSvc)))
	mux.Handle("/api/traffic-safety", auth(handlers.TrafficSafety(violationSvc)))

	// Analytics / reports / dashboard
	mux.Handle("/api/analytics", auth(handlers.Analytics(analyticsSvc)))
	mux.Handle("/api/analytics/", auth(handlers.AnalyticsByID(analyticsSvc)))

	mux.Handle("/api/analytics/surveys/", auth(handlers.RunSurveyAnalytics(analyticsSvc)))
	mux.Handle("/api/analytics/traffic-safety/run", auth(handlers.RunTrafficSafetyAnalytics(analyticsSvc)))
	mux.Handle("/api/analytics/crime/run", auth(handlers.RunCrimeAnalytics(analyticsSvc)))
	mux.Handle("/api/analytics/residence/run", auth(handlers.RunResidenceAnalytics(analyticsSvc)))

	mux.Handle("/api/reports", auth(handlers.Reports(analyticsSvc)))
	mux.Handle("/api/reports/", auth(handlers.ReportByID(analyticsSvc)))

	mux.Handle("/api/dashboard", auth(handlers.Dashboard(analyticsSvc)))
}
