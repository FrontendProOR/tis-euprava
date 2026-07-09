package main

import (
	"log"
	"net/http"
	"time"

	"github.com/rs/cors"

	"tis-euprava/zzs-statistika/internal/api"
	"tis-euprava/zzs-statistika/internal/config"
	"tis-euprava/zzs-statistika/internal/integration"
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

	log.Println("Povezano na PostgreSQL bazu uspešno!")
	log.Printf("Servis '%s' sluša na portu %s\n", cfg.ServiceName, cfg.HTTPPort)

	// Repositories
	surveyRepo := repository.NewPostgresSurveyRepository(db)
	violationRepo := repository.NewPostgresViolationRepository(db)
	analyticsRepo := repository.NewPostgresAnalyticsRepository(db)

	// Integration client (ZZS -> MUP)
	mupClient := integration.NewMUPClient(cfg.MUPBaseURL)

	// Services
	anonymizationService := service.NewAnonymizationService()
	surveyService := service.NewSurveyService(surveyRepo, anonymizationService)
	violationService := service.NewViolationService(violationRepo, anonymizationService)
	violationService.SetMUPClient(mupClient)
	analyticsService := service.NewAnalyticsService(analyticsRepo, surveyRepo, violationRepo)
	analyticsService.SetMUPClient(mupClient)

	// Router
	mux := http.NewServeMux()
	api.RegisterRoutes(
		mux,
		cfg.SSOBaseURL,
		surveyService,
		violationService,
		analyticsService,
	)

	// CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5173",
		},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPatch,
			http.MethodPut,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowedHeaders: []string{
			"Content-Type",
			"Authorization",
		},
	})

	handler := c.Handler(mux)

	// HTTP server
	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}
