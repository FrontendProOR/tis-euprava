package handlers

import (
	"encoding/json"
	"net/http"

	"tis-euprava/mup-gradjani/internal/service"
)

type payReq struct {
	RequestID string  `json:"requestId"`
	Amount    float64 `json:"amount"`
	Reference string  `json:"reference"`
}

func Payments(svc *service.PaymentService, citizenSvc *service.CitizenService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var req payReq
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}
			p, err := svc.Pay(req.RequestID, req.Amount, req.Reference)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, p)
			return

		case http.MethodGet:
			reqID := r.URL.Query().Get("requestId")
			if reqID != "" {
				// fetch single payment for a specific request
				p, err := svc.GetByRequestID(reqID)
				if err != nil {
					writeError(w, http.StatusBadRequest, err.Error())
					return
				}
				writeJSON(w, http.StatusOK, p)
				return
			}

			// list payments: CITIZEN sees only theirs, OFFICER sees all
			role := r.Header.Get(AuthHeaderRole)
			userID := r.Header.Get(AuthHeaderUserID)
			var list interface{}
			var err error
			if role == "CITIZEN" {
				citizen, citizenErr := citizenSvc.EnsureByUserID(userID)
				if citizenErr != nil {
					writeError(w, http.StatusForbidden, "forbidden")
					return
				}
				list, err = svc.ListByCitizenID(citizen.ID)
			} else {
				list, err = svc.ListAll()
			}
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, list)
			return

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	}
}
