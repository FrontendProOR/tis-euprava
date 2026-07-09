package repository

import "tis-euprava/zzs-statistika/internal/domain"

type SurveyRepository interface {
	CreateSurvey(survey *domain.Survey) error
	UpdateSurvey(survey *domain.Survey) error
	FindSurveyByID(id string) (*domain.Survey, error)
	ListSurveys() ([]domain.Survey, error)
	CloseSurvey(id string) error

	CreateQuestion(question *domain.SurveyQuestion) error
	ListQuestionsBySurveyID(surveyID string) ([]domain.SurveyQuestion, error)

	CreateSample(sample *domain.SurveySample) error
	UpdateSample(sample *domain.SurveySample) error
	FindSampleBySurveyID(surveyID string) (*domain.SurveySample, error)

	ReplaceSegments(sampleID string, segments []domain.SampleSegment) error
	ListSegmentsBySampleID(sampleID string) ([]domain.SampleSegment, error)

	ReplaceStrata(sampleID string, strata []domain.SampleStratum) error
	ListStrataBySampleID(sampleID string) ([]domain.SampleStratum, error)

	SaveRepresentativenessChecks(sampleID string, checks []domain.RepresentativenessCheck) error
	ListRepresentativenessChecks(sampleID string) ([]domain.RepresentativenessCheck, error)

	CreateEmailCampaign(campaign *domain.SurveyEmailCampaign) error
	ListEmailCampaignsBySurveyID(surveyID string) ([]domain.SurveyEmailCampaign, error)

	CreateResponse(response *domain.SurveyResponse) error
	CreateAnswers(answers []domain.SurveyAnswer) error
	ListResponsesBySurveyID(surveyID string) ([]domain.SurveyResponse, error)
	ListAnswersByResponseID(responseID string) ([]domain.SurveyAnswer, error)

	HasParticipated(surveyID, userID string) (bool, error)
	AddParticipant(surveyID, userID string) error
	ListParticipatedSurveyIDs(userID string) ([]string, error)
}