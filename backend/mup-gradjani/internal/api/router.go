package api

import (
	"net/http"

	"tis-euprava/mup-gradjani/internal/api/handlers"
	"tis-euprava/mup-gradjani/internal/service"
)

func RegisterRoutes(
	mux *http.ServeMux,
	ssoBaseURL string,
	reqSvc *service.RequestService,
	citizenSvc *service.CitizenService,
	apptSvc *service.AppointmentService,
	paySvc *service.PaymentService,
	certSvc *service.CertificateService,
	statsSvc *service.StatsService,
	reportSvc *service.ZZSReportService,
	offenseSvc *service.OffenseService,
) {
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})

	auth := AuthMiddleware(ssoBaseURL)

	mux.Handle("/api/requests", auth(handlers.Requests(reqSvc, citizenSvc)))
	mux.Handle("/api/requests/", auth(RequestRouter(reqSvc, citizenSvc, certSvc)))

	mux.Handle("/api/citizens", auth(handlers.Citizens(citizenSvc)))
	mux.Handle("/api/citizens/", auth(handlers.CitizenByID(citizenSvc)))

	mux.Handle("/api/appointments", auth(handlers.Appointments(apptSvc, citizenSvc)))
	mux.Handle("/api/appointments/", auth(handlers.AppointmentByID(apptSvc)))

	mux.Handle("/api/payments", auth(handlers.Payments(paySvc, citizenSvc)))

	mux.Handle("/api/certificates", auth(handlers.Certificates(certSvc, citizenSvc)))

	// Offenses (violations / crimes): officer entry + citizen view/pay.
	mux.Handle("/api/offenses", auth(handlers.Offenses(offenseSvc)))
	mux.Handle("/api/offenses/aggregate", auth(handlers.OffenseAggregate(offenseSvc)))
	mux.Handle("/api/offenses/mine", auth(handlers.OffensesMine(offenseSvc, citizenSvc)))
	mux.Handle("/api/offenses/", auth(handlers.OffenseByID(offenseSvc, citizenSvc)))

	// Integration endpoints consumed by the ZZS service (aggregated, non-personal data).
	mux.Handle("/api/integration/violations", auth(handlers.IntegrationViolations(statsSvc)))
	mux.Handle("/api/integration/crime", auth(handlers.IntegrationCrime(statsSvc)))
	mux.Handle("/api/integration/residence", auth(handlers.IntegrationResidence(statsSvc)))
	mux.Handle("/api/integration/reports", auth(handlers.ReceiveZZSReport(reportSvc)))

	// Officer view of reports received from ZZS.
	mux.Handle("/api/zzs-reports", auth(handlers.ListZZSReports(reportSvc)))
}
