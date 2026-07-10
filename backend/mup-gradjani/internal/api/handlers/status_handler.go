package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"tis-euprava/mup-gradjani/internal/service"
)

type updateStatusDTO struct {
	Status string `json:"status"`
}

// /api/requests/{id}/status -> PATCH
// CITIZEN može samo REJECT sopstvene zahteve
// MUP_OFFICER može bilo šta
func UpdateRequestStatus(svc *service.RequestService, citizenSvc *service.CitizenService, certSvc *service.CertificateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get(AuthHeaderUserID)
		role := r.Header.Get(AuthHeaderRole)

		if r.Method != http.MethodPatch {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		if !strings.HasSuffix(r.URL.Path, "/status") {
			writeError(w, http.StatusNotFound, "not found")
			return
		}

		id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/requests/"), "/status")

		var dto updateStatusDTO
		if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
			writeError(w, http.StatusBadRequest, "invalid json")
			return
		}

		// Za CITIZEN -> samo REJECTED i samo sopstveni zahtevi
		if role == "CITIZEN" {
			if dto.Status != "REJECTED" {
				writeError(w, http.StatusForbidden, "citizens can only reject their own requests")
				return
			}

			citizen, err := citizenSvc.EnsureByUserID(userID)
			if err != nil {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			// Provera da zahtev pripada ovom građaninu
			req, err := svc.GetByID(id)
			if err != nil {
				writeError(w, http.StatusNotFound, "request not found")
				return
			}
			if req.CitizenID != citizen.ID {
				writeError(w, http.StatusForbidden, "cannot modify someone else's request")
				return
			}
		}

		processedAt, err := svc.UpdateStatus(id, dto.Status)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		// Ako je zahtev ODOBREN, odmah generiši sertifikat
		if dto.Status == "APPROVED" || dto.Status == "ODOBREN" {
			_, _ = certSvc.GenerateCertificate(id) // generiši ali ignoriši grešku ako je već genisan
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"id":          id,
			"status":      dto.Status,
			"processedAt": processedAt,
		})
	}
}
