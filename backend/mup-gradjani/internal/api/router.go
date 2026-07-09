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
	mux.Handle("/api/appointments/", auth(handlers.AppointmentByID(apptSvc, citizenSvc)))

	mux.Handle("/api/payments", auth(handlers.Payments(paySvc, citizenSvc)))

	mux.Handle("/api/certificates", auth(handlers.Certificates(certSvc, citizenSvc)))

}
