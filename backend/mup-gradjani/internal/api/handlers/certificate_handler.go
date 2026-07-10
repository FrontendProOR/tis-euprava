package handlers

import (
	"net/http"
	"strings"

	"tis-euprava/mup-gradjani/internal/service"
)

// Certificates handles GET /api/certificates — list certificates for the caller.
func Certificates(svc *service.CertificateService, citizenSvc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "CITIZEN" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		var list interface{}
		var err error
		citizen, citizenErr := citizenSvc.EnsureByUserID(userID)
		if citizenErr != nil {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		list, err = svc.ListByCitizenID(citizen.ID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func CertificateByRequestID(svc *service.CertificateService, reqSvc *service.RequestService, citizenSvc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)
		if role != "CITIZEN" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		// /api/requests/{id}/certificate
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if len(parts) < 3 {
			writeError(w, http.StatusBadRequest, "bad path")
			return
		}

		requestID := parts[2]

		citizen, err := citizenSvc.EnsureByUserID(userID)
		if err != nil {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		req, err := reqSvc.GetByID(requestID)
		if err != nil {
			writeError(w, http.StatusNotFound, "request not found")
			return
		}
		if req.CitizenID != citizen.ID {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		pdfBytes, err := svc.GenerateCertificate(requestID)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		w.Header().Set("Content-Type", "application/pdf")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(pdfBytes)
	}
}
