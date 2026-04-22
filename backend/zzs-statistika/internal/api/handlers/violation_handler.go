package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"tis-euprava/zzs-statistika/internal/domain"
	"tis-euprava/zzs-statistika/internal/service"
)

type importViolationDTO struct {
	Records []importViolationRecordDTO `json:"records"`
}

type importViolationRecordDTO struct {
	ViolationType string `json:"violationType"`
	Region        string `json:"region"`
	Municipality  string `json:"municipality"`
	Count         int    `json:"count"`
	ReferenceDate string `json:"referenceDate"` // YYYY-MM-DD
}

type importCrimeDTO struct {
	Records []importCrimeRecordDTO `json:"records"`
}

type importCrimeRecordDTO struct {
	CrimeType     string `json:"crimeType"`
	Region        string `json:"region"`
	Municipality  string `json:"municipality"`
	Count         int    `json:"count"`
	ReferenceDate string `json:"referenceDate"` // YYYY-MM-DD
}

type importResidenceDTO struct {
	Records []importResidenceRecordDTO `json:"records"`
}

type importResidenceRecordDTO struct {
	Region        string `json:"region"`
	Municipality  string `json:"municipality"`
	Population    int    `json:"population"`
	ReferenceDate string `json:"referenceDate"` // YYYY-MM-DD
}

type generateTrafficSafetyDTO struct {
	PeriodFrom string `json:"periodFrom"` // YYYY-MM-DD
	PeriodTo   string `json:"periodTo"`   // YYYY-MM-DD
}

func Violations(svc *service.ViolationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		switch r.Method {
		case http.MethodPost:
			var dto importViolationDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			records := make([]domain.ViolationRecord, 0, len(dto.Records))
			for _, item := range dto.Records {
				refDate, err := time.Parse("2006-01-02", item.ReferenceDate)
				if err != nil {
					writeError(w, http.StatusBadRequest, "referenceDate must be YYYY-MM-DD")
					return
				}

				records = append(records, domain.ViolationRecord{
					ViolationType: item.ViolationType,
					Region:        item.Region,
					Municipality:  item.Municipality,
					Count:         item.Count,
					ReferenceDate: refDate,
				})
			}

			batch, err := svc.ImportViolationsFromMUP(userID, records)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, batch)

		case http.MethodGet:
			list, err := svc.ListViolations()
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, list)

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func Crime(svc *service.ViolationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		switch r.Method {
		case http.MethodPost:
			var dto importCrimeDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			records := make([]domain.CrimeRecord, 0, len(dto.Records))
			for _, item := range dto.Records {
				refDate, err := time.Parse("2006-01-02", item.ReferenceDate)
				if err != nil {
					writeError(w, http.StatusBadRequest, "referenceDate must be YYYY-MM-DD")
					return
				}

				records = append(records, domain.CrimeRecord{
					CrimeType:     item.CrimeType,
					Region:        item.Region,
					Municipality:  item.Municipality,
					Count:         item.Count,
					ReferenceDate: refDate,
				})
			}

			batch, err := svc.ImportCrimeFromMUP(userID, records)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, batch)

		case http.MethodGet:
			list, err := svc.ListCrimeRecords()
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, list)

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func Residence(svc *service.ViolationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		switch r.Method {
		case http.MethodPost:
			var dto importResidenceDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			records := make([]domain.ResidenceStatistic, 0, len(dto.Records))
			for _, item := range dto.Records {
				refDate, err := time.Parse("2006-01-02", item.ReferenceDate)
				if err != nil {
					writeError(w, http.StatusBadRequest, "referenceDate must be YYYY-MM-DD")
					return
				}

				records = append(records, domain.ResidenceStatistic{
					Region:        item.Region,
					Municipality:  item.Municipality,
					Population:    item.Population,
					ReferenceDate: refDate,
				})
			}

			batch, err := svc.ImportResidenceFromMUP(userID, records)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, batch)

		case http.MethodGet:
			list, err := svc.ListResidenceStatistics()
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, list)

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func TrafficSafety(svc *service.ViolationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)

		if role != "ZZS_ANALYST" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}

		switch r.Method {
		case http.MethodPost:
			var dto generateTrafficSafetyDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			periodFrom, err := time.Parse("2006-01-02", dto.PeriodFrom)
			if err != nil {
				writeError(w, http.StatusBadRequest, "periodFrom must be YYYY-MM-DD")
				return
			}

			periodTo, err := time.Parse("2006-01-02", dto.PeriodTo)
			if err != nil {
				writeError(w, http.StatusBadRequest, "periodTo must be YYYY-MM-DD")
				return
			}

			stats, err := svc.GenerateTrafficSafetyStatistics(periodFrom, periodTo)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, stats)

		case http.MethodGet:
			list, err := svc.ListTrafficSafetyStatistics()
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, list)

		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}