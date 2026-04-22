package domain

import "time"

type SurveyResponse struct {
	ID              string    `json:"id" db:"id"`
	SurveyID        string    `json:"surveyId" db:"survey_id"`
	AnonymousToken  string    `json:"anonymousToken" db:"anonymous_token"`
	RespondentEmail string    `json:"respondentEmail,omitempty" db:"respondent_email"`
	SubmittedAt     time.Time `json:"submittedAt" db:"submitted_at"`
	Valid           bool      `json:"valid" db:"valid"`
	Anonymized      bool      `json:"anonymized" db:"anonymized"`
}

type SurveyAnswer struct {
	ID         string `json:"id" db:"id"`
	ResponseID string `json:"responseId" db:"response_id"`
	QuestionID string `json:"questionId" db:"question_id"`
	Value      string `json:"value" db:"value"`
}

type ValidationResult struct {
	Valid    bool     `json:"valid"`
	Messages []string `json:"messages"`
}

type RespondentMetadata struct {
	AgeGroup    string `json:"ageGroup,omitempty"`
	Gender      string `json:"gender,omitempty"`
	Region      string `json:"region,omitempty"`
	Occupation  string `json:"occupation,omitempty"`
	Education   string `json:"education,omitempty"`
}