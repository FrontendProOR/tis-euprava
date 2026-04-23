package service

import (
	"errors"
	"strings"
	"time"

	"tis-euprava/zzs-statistika/internal/domain"
	"tis-euprava/zzs-statistika/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrSurveyNotFound          = errors.New("survey not found")
	ErrSurveyClosed            = errors.New("survey is closed")
	ErrSurveyNotActive         = errors.New("survey is not active")
	ErrSurveyValidation        = errors.New("survey validation error")
	ErrSurveyResponseInvalid   = errors.New("survey response invalid")
	ErrSampleNotFound          = errors.New("survey sample not found")
)

type SurveyService struct {
	repo          repository.SurveyRepository
	anonymization *AnonymizationService
}

func NewSurveyService(repo repository.SurveyRepository, anonymization *AnonymizationService) *SurveyService {
	return &SurveyService{
		repo:          repo,
		anonymization: anonymization,
	}
}

func (s *SurveyService) CreateSurvey(title, description, createdBy string, questions []domain.SurveyQuestion) (*domain.Survey, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	createdBy = strings.TrimSpace(createdBy)

	if title == "" {
		return nil, errors.New("survey title is required")
	}
	if createdBy == "" {
		return nil, errors.New("createdBy is required")
	}
	if len(questions) == 0 {
		return nil, errors.New("survey must contain at least one question")
	}

	now := time.Now().UTC()

	survey := &domain.Survey{
		ID:          uuid.NewString(),
		Title:       title,
		Description: description,
		Status:      domain.SurveyDraft,
		CreatedBy:   createdBy,
		CreatedAt:   now,
	}

	if err := s.repo.CreateSurvey(survey); err != nil {
		return nil, err
	}

	for i := range questions {
		questions[i].ID = uuid.NewString()
		questions[i].SurveyID = survey.ID
		if questions[i].OrderIndex == 0 {
			questions[i].OrderIndex = i + 1
		}
		if err := s.validateQuestion(&questions[i]); err != nil {
			return nil, err
		}
		if err := s.repo.CreateQuestion(&questions[i]); err != nil {
			return nil, err
		}
	}

	// after full creation, survey becomes active
	survey.Status = domain.SurveyActive
	if err := s.repo.UpdateSurvey(survey); err != nil {
		return nil, err
	}

	return survey, nil
}

func (s *SurveyService) ListSurveys() ([]domain.Survey, error) {
	return s.repo.ListSurveys()
}

func (s *SurveyService) GetSurveyByID(id string) (*domain.Survey, []domain.SurveyQuestion, error) {
	survey, err := s.repo.FindSurveyByID(id)
	if err != nil {
		return nil, nil, ErrSurveyNotFound
	}

	questions, err := s.repo.ListQuestionsBySurveyID(id)
	if err != nil {
		return nil, nil, err
	}

	return survey, questions, nil
}

func (s *SurveyService) CloseSurvey(id string) error {
	survey, err := s.repo.FindSurveyByID(id)
	if err != nil {
		return ErrSurveyNotFound
	}

	if survey.Status == domain.SurveyClosed {
		return ErrSurveyClosed
	}

	now := time.Now().UTC()
	survey.Status = domain.SurveyClosed
	survey.ClosedAt = &now

	if err := s.repo.UpdateSurvey(survey); err != nil {
		return err
	}

	return s.repo.CloseSurvey(id)
}

func (s *SurveyService) ConfigureSample(
	surveyID string,
	targetPopulation string,
	sampleSize int,
	selectionMethod string,
	segments []domain.SampleSegment,
	strata []domain.SampleStratum,
) (*domain.SurveySample, error) {
	survey, err := s.repo.FindSurveyByID(surveyID)
	if err != nil {
		return nil, ErrSurveyNotFound
	}
	if survey.Status == domain.SurveyClosed {
		return nil, ErrSurveyClosed
	}

	targetPopulation = strings.TrimSpace(targetPopulation)
	selectionMethod = strings.TrimSpace(selectionMethod)

	if targetPopulation == "" {
		return nil, errors.New("targetPopulation is required")
	}
	if sampleSize <= 0 {
		return nil, errors.New("sampleSize must be greater than 0")
	}
	if selectionMethod == "" {
		return nil, errors.New("selectionMethod is required")
	}

	existing, err := s.repo.FindSampleBySurveyID(surveyID)
	now := time.Now().UTC()

	if err != nil {
		sample := &domain.SurveySample{
			ID:               uuid.NewString(),
			SurveyID:         surveyID,
			TargetPopulation: targetPopulation,
			SampleSize:       sampleSize,
			SelectionMethod:  selectionMethod,
			CreatedAt:        now,
		}
		if err := s.repo.CreateSample(sample); err != nil {
			return nil, err
		}
		existing = sample
	} else {
		existing.TargetPopulation = targetPopulation
		existing.SampleSize = sampleSize
		existing.SelectionMethod = selectionMethod
		if err := s.repo.UpdateSample(existing); err != nil {
			return nil, err
		}
	}

	for i := range segments {
		segments[i].ID = uuid.NewString()
		segments[i].SampleID = existing.ID
	}
	if err := s.repo.ReplaceSegments(existing.ID, segments); err != nil {
		return nil, err
	}

	for i := range strata {
		strata[i].ID = uuid.NewString()
		strata[i].SampleID = existing.ID
	}
	if err := s.repo.ReplaceStrata(existing.ID, strata); err != nil {
		return nil, err
	}

	checks := s.buildRepresentativenessChecks(existing.ID, segments, strata)
	if err := s.repo.SaveRepresentativenessChecks(existing.ID, checks); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *SurveyService) GetSampleConfig(surveyID string) (
	*domain.SurveySample,
	[]domain.SampleSegment,
	[]domain.SampleStratum,
	[]domain.RepresentativenessCheck,
	error,
) {
	sample, err := s.repo.FindSampleBySurveyID(surveyID)
	if err != nil {
		return nil, nil, nil, nil, ErrSampleNotFound
	}

	segments, err := s.repo.ListSegmentsBySampleID(sample.ID)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	strata, err := s.repo.ListStrataBySampleID(sample.ID)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	checks, err := s.repo.ListRepresentativenessChecks(sample.ID)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	return sample, segments, strata, checks, nil
}

func (s *SurveyService) SendSurveyByEmail(surveyID, subject, body string, recipients []string) (*domain.SurveyEmailCampaign, error) {
	survey, err := s.repo.FindSurveyByID(surveyID)
	if err != nil {
		return nil, ErrSurveyNotFound
	}
	if survey.Status != domain.SurveyActive {
		return nil, ErrSurveyNotActive
	}

	subject = strings.TrimSpace(subject)
	body = strings.TrimSpace(body)
	if subject == "" {
		return nil, errors.New("subject is required")
	}
	if body == "" {
		return nil, errors.New("body is required")
	}
	if len(recipients) == 0 {
		return nil, errors.New("at least one recipient is required")
	}

	// Faculty-project-friendly implementation:
	// we persist the campaign as proof of dispatch, without requiring real SMTP.
	campaign := &domain.SurveyEmailCampaign{
		ID:        uuid.NewString(),
		SurveyID:  surveyID,
		Subject:   subject,
		Body:      body,
		SentCount: len(recipients),
		SentAt:    time.Now().UTC(),
	}

	if err := s.repo.CreateEmailCampaign(campaign); err != nil {
		return nil, err
	}

	return campaign, nil
}

func (s *SurveyService) SubmitResponse(
	surveyID string,
	respondentEmail string,
	metadata domain.RespondentMetadata,
	answers []domain.SurveyAnswer,
) (*domain.SurveyResponse, error) {
	survey, err := s.repo.FindSurveyByID(surveyID)
	if err != nil {
		return nil, ErrSurveyNotFound
	}
	if survey.Status != domain.SurveyActive {
		return nil, ErrSurveyNotActive
	}

	questions, err := s.repo.ListQuestionsBySurveyID(surveyID)
	if err != nil {
		return nil, err
	}

	validation := s.ValidateResponse(questions, answers)
	if !validation.Valid {
		return nil, ErrSurveyResponseInvalid
	}

	response := &domain.SurveyResponse{
		ID:              uuid.NewString(),
		SurveyID:        surveyID,
		AnonymousToken:  s.anonymization.GenerateAnonymousToken(),
		RespondentEmail: strings.TrimSpace(strings.ToLower(respondentEmail)),
		SubmittedAt:     time.Now().UTC(),
		Valid:           true,
		Anonymized:      true,
	}

	response = s.anonymization.AnonymizeSurveyResponse(response)

	if err := s.repo.CreateResponse(response); err != nil {
		return nil, err
	}

	for i := range answers {
		answers[i].ID = uuid.NewString()
		answers[i].ResponseID = response.ID
	}

	if err := s.repo.CreateAnswers(answers); err != nil {
		return nil, err
	}

	return response, nil
}

func (s *SurveyService) ListResponsesBySurveyID(surveyID string) ([]domain.SurveyResponse, error) {
	_, err := s.repo.FindSurveyByID(surveyID)
	if err != nil {
		return nil, ErrSurveyNotFound
	}
	return s.repo.ListResponsesBySurveyID(surveyID)
}

func (s *SurveyService) GetResponseAnswers(responseID string) ([]domain.SurveyAnswer, error) {
	return s.repo.ListAnswersByResponseID(responseID)
}

func (s *SurveyService) ValidateResponse(
	questions []domain.SurveyQuestion,
	answers []domain.SurveyAnswer,
) domain.ValidationResult {
	result := domain.ValidationResult{
		Valid:    true,
		Messages: []string{},
	}

	answerMap := make(map[string]string)
	for _, answer := range answers {
		answerMap[answer.QuestionID] = strings.TrimSpace(answer.Value)
	}

	for _, question := range questions {
		value, exists := answerMap[question.ID]

		if question.Required && (!exists || value == "") {
			result.Valid = false
			result.Messages = append(result.Messages, "required question missing: "+question.Text)
			continue
		}

		if !exists || value == "" {
			continue
		}

		switch question.Type {
		case domain.QuestionNumber:
			if !isNumeric(value) {
				result.Valid = false
				result.Messages = append(result.Messages, "question must be numeric: "+question.Text)
			}
		case domain.QuestionBoolean:
			if value != "true" && value != "false" {
				result.Valid = false
				result.Messages = append(result.Messages, "question must be boolean: "+question.Text)
			}
		case domain.QuestionSingleChoice:
			if len(question.Options) > 0 && !contains(question.Options, value) {
				result.Valid = false
				result.Messages = append(result.Messages, "invalid option for question: "+question.Text)
			}
		case domain.QuestionMultiChoice:
			parts := splitCSV(value)
			for _, part := range parts {
				if len(question.Options) > 0 && !contains(question.Options, part) {
					result.Valid = false
					result.Messages = append(result.Messages, "invalid multi-choice option for question: "+question.Text)
				}
			}
		}
	}

	return result
}

func (s *SurveyService) validateQuestion(q *domain.SurveyQuestion) error {
	q.Text = strings.TrimSpace(q.Text)
	if q.Text == "" {
		return errors.New("question text is required")
	}
	if q.OrderIndex <= 0 {
		return errors.New("question orderIndex must be > 0")
	}

	switch q.Type {
	case domain.QuestionText,
		domain.QuestionNumber,
		domain.QuestionSingleChoice,
		domain.QuestionMultiChoice,
		domain.QuestionBoolean:
		return nil
	default:
		return errors.New("invalid question type")
	}
}

func (s *SurveyService) buildRepresentativenessChecks(
	sampleID string,
	segments []domain.SampleSegment,
	strata []domain.SampleStratum,
) []domain.RepresentativenessCheck {
	checks := make([]domain.RepresentativenessCheck, 0)

	now := time.Now().UTC()

	// Simple faculty-project-friendly representativeness heuristic.
	checks = append(checks, domain.RepresentativenessCheck{
		ID:            uuid.NewString(),
		SampleID:      sampleID,
		MetricName:    "segmentCoverage",
		ExpectedValue: 1,
		ActualValue:   float64(len(segments)),
		Passed:        len(segments) > 0,
		CheckedAt:     now,
	})

	totalWeight := 0.0
	for _, stratum := range strata {
		totalWeight += stratum.Weight
	}

	checks = append(checks, domain.RepresentativenessCheck{
		ID:            uuid.NewString(),
		SampleID:      sampleID,
		MetricName:    "strataWeightSum",
		ExpectedValue: 1.0,
		ActualValue:   totalWeight,
		Passed:        totalWeight >= 0.99 && totalWeight <= 1.01,
		CheckedAt:     now,
	})

	return checks
}