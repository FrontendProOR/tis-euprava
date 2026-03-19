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
	err = http.ListenAndServe(":"+cfg.HTTPPort, router)
	if err != nil {
		log.Fatal(err)
	}
}
