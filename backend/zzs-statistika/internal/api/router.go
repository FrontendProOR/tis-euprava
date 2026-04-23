package api

import (
	"net/http"

	"tis-euprava/zzs-statistika/internal/api/handlers"
	"tis-euprava/zzs-statistika/internal/service"
)

// NewRouter initializes handlers for the ZZS statistics service.
func NewRouter(analyticsSvc *service.AnalyticsService) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.Handle("/api/analytics/overview", handlers.AnalyticsOverview(analyticsSvc))
	mux.Handle("/api/analytics/by-type", handlers.AnalyticsByType(analyticsSvc))

	// Integration endpoints
	mux.HandleFunc("/api/integration/mup-events", handlers.ReceiveMupEvent)
	mux.HandleFunc("/api/integration/health", handlers.IntegrationHealthHandler)

	return mux
}
