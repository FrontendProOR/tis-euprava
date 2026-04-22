package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"tis-euprava/zzs-statistika/internal/domain"
	"tis-euprava/zzs-statistika/internal/service"
)

type createSurveyQuestionDTO struct {
	Text       string   `json:"text"`
	Type       string   `json:"type"`
	Required   bool     `json:"required"`
	OrderIndex int      `json:"orderIndex"`
	Options    []string `json:"options"`
}

type createSurveyDTO struct {
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Questions   []createSurveyQuestionDTO `json:"questions"`
}

type configureSampleDTO struct {
	TargetPopulation string                  `json:"targetPopulation"`
	SampleSize       int                     `json:"sampleSize"`
	SelectionMethod  string                  `json:"selectionMethod"`
	Segments         []domain.SampleSegment  `json:"segments"`
	Strata           []domain.SampleStratum  `json:"strata"`
}

type sendSurveyEmailDTO struct {
	Subject    string   `json:"subject"`
	Body       string   `json:"body"`
	Recipients []string `json:"recipients"`
}

type submitSurveyResponseDTO struct {
	RespondentEmail string                    `json:"respondentEmail"`
	Metadata        domain.RespondentMetadata `json:"metadata"`
	Answers         []submitSurveyAnswerDTO   `json:"answers"`
}

type submitSurveyAnswerDTO struct {
	QuestionID string `json:"questionId"`
	Value      string `json:"value"`
}

func Surveys(svc *service.SurveyService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get(AuthHeaderRole)
		userID := r.Header.Get(AuthHeaderUserID)

		switch r.Method {
		case http.MethodPost:
			if role != "ZZS_ANALYST" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			var dto createSurveyDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			questions := make([]domain.SurveyQuestion, 0, len(dto.Questions))
			for _, q := range dto.Questions {
				questions = append(questions, domain.SurveyQuestion{
					Text:       q.Text,
					Type:       domain.QuestionType(strings.TrimSpace(q.Type)),
					Required:   q.Required,
					OrderIndex: q.OrderIndex,
					Options:    q.Options,
				})
			}

			survey, err := svc.CreateSurvey(dto.Title, dto.Description, userID, questions)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusCreated, survey)

		case http.MethodGet:
			if role != "ZZS_ANALYST" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			list, err := svc.ListSurveys()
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

func SurveyByID(svc *service.SurveyService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/surveys/"), "/")
		if path == "" {
			writeError(w, http.StatusBadRequest, "missing survey id")
			return
		}

		parts := strings.Split(path, "/")
		surveyID := parts[0]

		role := r.Header.Get(AuthHeaderRole)

		// /api/surveys/{id}
		if len(parts) == 1 {
			if r.Method != http.MethodGet {
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}
			if role != "ZZS_ANALYST" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			survey, questions, err := svc.GetSurveyByID(surveyID)
			if err != nil {
				writeError(w, http.StatusNotFound, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, map[string]any{
				"survey":    survey,
				"questions": questions,
			})
			return
		}

		// /api/surveys/{id}/close
		if len(parts) == 2 && parts[1] == "close" {
			if r.Method != http.MethodPatch {
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}
			if role != "ZZS_ANALYST" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			if err := svc.CloseSurvey(surveyID); err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, map[string]any{
				"id":     surveyID,
				"status": "CLOSED",
			})
			return
		}

		// /api/surveys/{id}/send-email
		if len(parts) == 2 && parts[1] == "send-email" {
			if r.Method != http.MethodPost {
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
				return
			}
			if role != "ZZS_ANALYST" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			var dto sendSurveyEmailDTO
			if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
				writeError(w, http.StatusBadRequest, "invalid json")
				return
			}

			campaign, err := svc.SendSurveyByEmail(surveyID, dto.Subject, dto.Body, dto.Recipients)
			if err != nil {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}

			writeJSON(w, http.StatusOK, campaign)
			return
		}

		// /api/surveys/{id}/sample
		if len(parts) == 2 && parts[1] == "sample" {
			if role != "ZZS_ANALYST" {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}

			switch r.Method {
			case http.MethodPatch:
				var dto configureSampleDTO
				if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
					writeError(w, http.StatusBadRequest, "invalid json")
					return
				}

				sample, err := svc.ConfigureSample(
					surveyID,
					dto.TargetPopulation,
					dto.SampleSize,
					dto.SelectionMethod,
					dto.Segments,
					dto.Strata,
				)
				if err != nil {
					writeError(w, http.StatusBadRequest, err.Error())
					return
				}

				writeJSON(w, http.StatusOK, sample)

			case http.MethodGet:
				sample, segments, strata, checks, err := svc.GetSampleConfig(surveyID)
				if err != nil {
					writeError(w, http.StatusBadRequest, err.Error())
					return
				}

				writeJSON(w, http.StatusOK, map[string]any{
					"sample":    sample,
					"segments":  segments,
					"strata":    strata,
					"checks":    checks,
				})

			default:
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

		// /api/surveys/{id}/responses
		if len(parts) == 2 && parts[1] == "responses" {
			switch r.Method {
			case http.MethodPost:
				if role != "CITIZEN" && role != "ZZS_ANALYST" {
					writeError(w, http.StatusForbidden, "forbidden")
					return
				}

				var dto submitSurveyResponseDTO
				if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
					writeError(w, http.StatusBadRequest, "invalid json")
					return
				}

				answers := make([]domain.SurveyAnswer, 0, len(dto.Answers))
				for _, a := range dto.Answers {
					answers = append(answers, domain.SurveyAnswer{
						QuestionID: a.QuestionID,
						Value:      a.Value,
					})
				}

				response, err := svc.SubmitResponse(surveyID, dto.RespondentEmail, dto.Metadata, answers)
				if err != nil {
					writeError(w, http.StatusBadRequest, err.Error())
					return
				}

				writeJSON(w, http.StatusCreated, response)

			case http.MethodGet:
				if role != "ZZS_ANALYST" {
					writeError(w, http.StatusForbidden, "forbidden")
					return
				}

				responses, err := svc.ListResponsesBySurveyID(surveyID)
				if err != nil {
					writeError(w, http.StatusBadRequest, err.Error())
					return
				}

				writeJSON(w, http.StatusOK, responses)

			default:
				writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

		writeError(w, http.StatusNotFound, "not found")
	}
}