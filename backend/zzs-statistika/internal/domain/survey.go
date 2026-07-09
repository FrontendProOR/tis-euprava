package domain

import "time"

type SurveyStatus string

const (
	SurveyDraft  SurveyStatus = "DRAFT"
	SurveyActive SurveyStatus = "ACTIVE"
	SurveyClosed SurveyStatus = "CLOSED"
)

type QuestionType string

const (
	QuestionText         QuestionType = "TEXT"
	QuestionNumber       QuestionType = "NUMBER"
	QuestionSingleChoice QuestionType = "SINGLE_CHOICE"
	QuestionMultiChoice  QuestionType = "MULTI_CHOICE"
	QuestionBoolean      QuestionType = "BOOLEAN"
)

type Survey struct {
	ID          string       `json:"id" db:"id"`
	Title       string       `json:"title" db:"title"`
	Description string       `json:"description" db:"description"`
	Status      SurveyStatus `json:"status" db:"status"`
	CreatedBy   string       `json:"createdBy" db:"created_by"`
	CreatedAt   time.Time    `json:"createdAt" db:"created_at"`
	ClosedAt    *time.Time   `json:"closedAt,omitempty" db:"closed_at"`
}

type SurveyQuestion struct {
	ID         string       `json:"id" db:"id"`
	SurveyID   string       `json:"surveyId" db:"survey_id"`
	Text       string       `json:"text" db:"text"`
	Type       QuestionType `json:"type" db:"type"`
	Required   bool         `json:"required" db:"required"`
	OrderIndex int          `json:"orderIndex" db:"order_index"`
	Options    []string     `json:"options,omitempty" db:"-"`
	// MinValue/MaxValue apply only to NUMBER questions; nil means "no bound".
	MinValue *float64 `json:"minValue,omitempty" db:"min_value"`
	MaxValue *float64 `json:"maxValue,omitempty" db:"max_value"`
}

type SurveySample struct {
	ID                  string    `json:"id" db:"id"`
	SurveyID            string    `json:"surveyId" db:"survey_id"`
	TargetPopulation    string    `json:"targetPopulation" db:"target_population"`
	SampleSize          int       `json:"sampleSize" db:"sample_size"`
	SelectionMethod     string    `json:"selectionMethod" db:"selection_method"`
	CreatedAt           time.Time `json:"createdAt" db:"created_at"`
}

type SampleSegment struct {
	ID          string `json:"id" db:"id"`
	SampleID    string `json:"sampleId" db:"sample_id"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
	Criteria    string `json:"criteria" db:"criteria"`
}

type SampleStratum struct {
	ID          string  `json:"id" db:"id"`
	SampleID    string  `json:"sampleId" db:"sample_id"`
	Name        string  `json:"name" db:"name"`
	Description string  `json:"description" db:"description"`
	Weight      float64 `json:"weight" db:"weight"`
}

type RepresentativenessCheck struct {
	ID            string    `json:"id" db:"id"`
	SampleID      string    `json:"sampleId" db:"sample_id"`
	MetricName    string    `json:"metricName" db:"metric_name"`
	ExpectedValue float64   `json:"expectedValue" db:"expected_value"`
	ActualValue   float64   `json:"actualValue" db:"actual_value"`
	Passed        bool      `json:"passed" db:"passed"`
	CheckedAt     time.Time `json:"checkedAt" db:"checked_at"`
}

type SurveyEmailCampaign struct {
	ID         string    `json:"id" db:"id"`
	SurveyID   string    `json:"surveyId" db:"survey_id"`
	Subject    string    `json:"subject" db:"subject"`
	Body       string    `json:"body" db:"body"`
	SentCount  int       `json:"sentCount" db:"sent_count"`
	SentAt     time.Time `json:"sentAt" db:"sent_at"`
}