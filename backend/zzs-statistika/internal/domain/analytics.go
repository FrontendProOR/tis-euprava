package domain

type AnalyticsOverview struct {
	Citizens          int `json:"citizens"`
	Requests          int `json:"requests"`
	Appointments      int `json:"appointments"`
	Payments          int `json:"payments"`
	Certificates      int `json:"certificates"`
	ApprovedRequests  int `json:"approvedRequests"`
	SubmittedRequests int `json:"submittedRequests"`
	InProcessRequests int `json:"inProcessRequests"`
	RejectedRequests  int `json:"rejectedRequests"`
}

type AnalyticsResult struct {
	Metric   string  `json:"metric" db:"metric"`
	Value    float64 `json:"value" db:"value"`
	Type     string  `json:"type" db:"type"`
	SurveyID string  `json:"survey_id" db:"survey_id"`
	Count    int     `json:"count" db:"count"`
}

type RequestsByType struct {
	Type  string `json:"type" db:"type"`
	Count int    `json:"count" db:"count"`
}
