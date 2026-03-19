package api

import (
	"net/http"
	"strings"

	"tis-euprava/mup-gradjani/internal/api/handlers"
	"tis-euprava/mup-gradjani/internal/service"
)

func RequestRouter(svc *service.RequestService, citizenSvc *service.CitizenService, certSvc *service.CertificateService) http.HandlerFunc {
	getOne := handlers.RequestByID(svc, citizenSvc)
	patchStatus := handlers.UpdateRequestStatus(svc, citizenSvc, certSvc)
	getCert := handlers.CertificateByRequestID(certSvc, svc, citizenSvc)

	return func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/status") {
			patchStatus(w, r)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/certificate") {
			getCert(w, r)
			return
		}
		getOne(w, r)
	}
}
