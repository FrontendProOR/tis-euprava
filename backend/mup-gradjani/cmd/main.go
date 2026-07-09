package main

import (
	"log"
	"net/http"
	"time"

	"github.com/rs/cors"

	"tis-euprava/mup-gradjani/internal/api"
	"tis-euprava/mup-gradjani/internal/config"
	"tis-euprava/mup-gradjani/internal/integration"
	"tis-euprava/mup-gradjani/internal/repository"
	"tis-euprava/mup-gradjani/internal/service"
)

func main() {
	log.Println("MUP service started")

	cfg := config.LoadConfig()

	db, err := config.OpenDB(cfg)
	if err != nil {
		log.Fatalf("Greška pri otvaranju DB konekcije: %v", err)
	}
	defer db.Close()

	log.Println("Povezano na PostgreSQL bazu uspešno!")
	log.Printf("Servis '%s' sluša na portu %s\n", cfg.ServiceName, cfg.HTTPPort)

	// Repositories
	requestRepo := repository.NewPostgresRequestRepository(db)
	citizenRepo := repository.NewPostgresCitizenRepository(db)
	appointmentRepo := repository.NewPostgresAppointmentRepository(db)
	paymentRepo := repository.NewPostgresPaymentRepository(db)
	certificateRepo := repository.NewPostgresCertificateRepository(db)
	statsRepo := repository.NewPostgresStatsRepository(db)
	zzsReportRepo := repository.NewPostgresZZSReportRepository(db)
	offenseRepo := repository.NewPostgresOffenseRepository(db)

	// Integration clients
	zzsClient := integration.NewZZSClient(cfg.ZZSBaseURL)

	// Services
	requestService := service.NewRequestService(requestRepo, paymentRepo, appointmentRepo)
	requestService.SetZZSClient(zzsClient)
	citizenService := service.NewCitizenService(citizenRepo)
	appointmentService := service.NewAppointmentService(appointmentRepo, requestRepo, paymentRepo)
	paymentService := service.NewPaymentService(paymentRepo, requestRepo)
	paymentService.SetZZSClient(zzsClient)
	certificateService := service.NewCertificateService(
		certificateRepo,
		requestRepo,
		paymentRepo,
		citizenRepo,
	)
	statsService := service.NewStatsService(statsRepo)
	zzsReportService := service.NewZZSReportService(zzsReportRepo)
	offenseService := service.NewOffenseService(offenseRepo, statsRepo, requestRepo, paymentRepo, appointmentRepo)

	// Router
	mux := http.NewServeMux()
	api.RegisterRoutes(
		mux,
		cfg.SSOBaseURL,
		requestService,
		citizenService,
		appointmentService,
		paymentService,
		certificateService,
		statsService,
		zzsReportService,
		offenseService,
	)
	c := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5173", // React (Vite)
		},
		AllowedMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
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
