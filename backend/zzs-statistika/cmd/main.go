package main

import (
	"fmt"
	"log"
	"net/http"
	"tis-euprava/zzs-statistika/internal/api"
	"tis-euprava/zzs-statistika/internal/config"
	"tis-euprava/zzs-statistika/internal/repository"
	"tis-euprava/zzs-statistika/internal/service"
)

func main() {
	log.Println("ZZS service started")

	cfg := config.LoadConfig()
	db, err := config.OpenDB(cfg)
	if err != nil {
		log.Fatalf("Greška pri otvaranju DB konekcije: %v", err)
	}
	defer db.Close()
	fmt.Printf("Servis '%s' sluša na portu %s\n", cfg.ServiceName, cfg.HTTPPort)
	fmt.Println("Povezano na PostgreSQL bazu uspešno!")

	analyticsRepo := repository.NewPostgresAnalyticsRepository(db)
	analyticsSvc := service.NewAnalyticsService(analyticsRepo)

	router := api.NewRouter(analyticsSvc)
	handler := withCORS(router)
	err = http.ListenAndServe(":"+cfg.HTTPPort, handler)
	if err != nil {
		log.Fatal(err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
