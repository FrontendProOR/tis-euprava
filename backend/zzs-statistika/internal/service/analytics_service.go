package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"tis-euprava/zzs-statistika/internal/domain"
	"tis-euprava/zzs-statistika/internal/integration"
	"tis-euprava/zzs-statistika/internal/repository"

	"github.com/google/uuid"
)

var (
	ErrAnalyticsRunNotFound = errors.New("analytics run not found")
	ErrReportNotFound       = errors.New("report not found")
	ErrNoSurveyResponses    = errors.New("no survey responses available")
)

type AnalyticsService struct {
	analyticsRepo repository.AnalyticsRepository
	surveyRepo    repository.SurveyRepository
	violationRepo repository.ViolationRepository
	mupClient     *integration.MUPClient
}

func NewAnalyticsService(
	analyticsRepo repository.AnalyticsRepository,
	surveyRepo repository.SurveyRepository,
	violationRepo repository.ViolationRepository,
) *AnalyticsService {
	return &AnalyticsService{
		analyticsRepo: analyticsRepo,
		surveyRepo:    surveyRepo,
		violationRepo: violationRepo,
	}
}

// SetMUPClient injects the client used to push final reports to the MUP service.
func (s *AnalyticsService) SetMUPClient(client *integration.MUPClient) {
	s.mupClient = client
}

func (s *AnalyticsService) GetOverview() (*domain.AnalyticsOverview, error) {
	return s.analyticsRepo.GetOverview()
}

func (s *AnalyticsService) GetRequestsByType() ([]domain.RequestsByType, error) {
	return s.analyticsRepo.GetRequestsByType()
}

// RunSurveyAnalytics analyzes all responses for a survey and stores aggregation results.
func (s *AnalyticsService) RunSurveyAnalytics(surveyID, executedBy string) (*domain.AnalyticsRun, []domain.AggregationResult, error) {
	executedBy = strings.TrimSpace(executedBy)
	if executedBy == "" {
		return nil, nil, errors.New("executedBy is required")
	}

	survey, err := s.surveyRepo.FindSurveyByID(surveyID)
	if err != nil {
		return nil, nil, ErrSurveyNotFound
	}

	responses, err := s.surveyRepo.ListResponsesBySurveyID(surveyID)
	if err != nil {
		return nil, nil, err
	}
	if len(responses) == 0 {
		return nil, nil, ErrNoSurveyResponses
	}

	run := &domain.AnalyticsRun{
		ID:         uuid.NewString(),
		SourceType: domain.AnalyticsSourceSurvey,
		SourceID:   surveyID,
		ExecutedBy: executedBy,
		ExecutedAt: time.Now().UTC(),
		Status:     "COMPLETED",
	}

	if err := s.analyticsRepo.CreateAnalyticsRun(run); err != nil {
		return nil, nil, err
	}

	questions, err := s.surveyRepo.ListQuestionsBySurveyID(surveyID)
	if err != nil {
		return nil, nil, err
	}

	results := make([]domain.AggregationResult, 0)

	// Basic metrics
	results = append(results, domain.AggregationResult{
		ID:             uuid.NewString(),
		AnalyticsRunID: run.ID,
		MetricName:     "Naslov ankete",
		MetricValue:    survey.Title,
		CreatedAt:      time.Now().UTC(),
	})

	results = append(results, domain.AggregationResult{
		ID:             uuid.NewString(),
		AnalyticsRunID: run.ID,
		MetricName:     "Broj odgovora",
		MetricValue:    fmt.Sprintf("%d", len(responses)),
		CreatedAt:      time.Now().UTC(),
	})

	results = append(results, domain.AggregationResult{
		ID:             uuid.NewString(),
		AnalyticsRunID: run.ID,
		MetricName:     "Broj pitanja",
		MetricValue:    fmt.Sprintf("%d", len(questions)),
		CreatedAt:      time.Now().UTC(),
	})

	// Aggregate answers by question
	for _, question := range questions {
		responseValues := make(map[string]int)

		for _, response := range responses {
			answers, err := s.surveyRepo.ListAnswersByResponseID(response.ID)
			if err != nil {
				return nil, nil, err
			}
			for _, answer := range answers {
				if answer.QuestionID == question.ID {
					key := strings.TrimSpace(answer.Value)
					if key == "" {
						key = "(empty)"
					}
					responseValues[key]++
				}
			}
		}

		metricPayload, _ := json.Marshal(responseValues)
		results = append(results, domain.AggregationResult{
			ID:             uuid.NewString(),
			AnalyticsRunID: run.ID,
			MetricName:     question.Text,
			MetricValue:    string(metricPayload),
			CreatedAt:      time.Now().UTC(),
		})
	}

	if err := s.analyticsRepo.SaveAggregationResults(results); err != nil {
		return nil, nil, err
	}

	return run, results, nil
}

// RunTrafficSafetyAnalytics builds aggregated analytics from previously imported violation data.
func (s *AnalyticsService) RunTrafficSafetyAnalytics(executedBy string, periodFrom, periodTo time.Time) (*domain.AnalyticsRun, []domain.AggregationResult, error) {
	executedBy = strings.TrimSpace(executedBy)
	if executedBy == "" {
		return nil, nil, errors.New("executedBy is required")
	}

	records, err := s.violationRepo.ListViolations()
	if err != nil {
		return nil, nil, err
	}
	if len(records) == 0 {
		return nil, nil, ErrNoViolationData
	}

	run := &domain.AnalyticsRun{
		ID:         uuid.NewString(),
		SourceType: domain.AnalyticsSourceTraffic,
		SourceID:   "traffic-safety",
		ExecutedBy: executedBy,
		ExecutedAt: time.Now().UTC(),
		Status:     "COMPLETED",
	}

	if err := s.analyticsRepo.CreateAnalyticsRun(run); err != nil {
		return nil, nil, err
	}

	total := 0
	byRegion := make(map[string]int)

	for _, record := range records {
		if record.ReferenceDate.Before(periodFrom) || record.ReferenceDate.After(periodTo) {
			continue
		}
		total += record.Count
		region := strings.TrimSpace(record.Region)
		if region == "" {
			region = "UNKNOWN"
		}
		byRegion[region] += record.Count
	}

	results := []domain.AggregationResult{
		{
			ID:             uuid.NewString(),
			AnalyticsRunID: run.ID,
			MetricName:     "trafficTotalCount",
			MetricValue:    fmt.Sprintf("%d", total),
			CreatedAt:      time.Now().UTC(),
		},
	}

	for region, count := range byRegion {
		results = append(results, domain.AggregationResult{
			ID:             uuid.NewString(),
			AnalyticsRunID: run.ID,
			MetricName:     "trafficRegion:" + region,
			MetricValue:    fmt.Sprintf("%d", count),
			CreatedAt:      time.Now().UTC(),
		})
	}

	if err := s.analyticsRepo.SaveAggregationResults(results); err != nil {
		return nil, nil, err
	}

	return run, results, nil
}

// RunCrimeAnalytics aggregates imported crime records.
func (s *AnalyticsService) RunCrimeAnalytics(executedBy string) (*domain.AnalyticsRun, []domain.AggregationResult, error) {
	executedBy = strings.TrimSpace(executedBy)
	if executedBy == "" {
		return nil, nil, errors.New("executedBy is required")
	}

	records, err := s.violationRepo.ListCrimeRecords()
	if err != nil {
		return nil, nil, err
	}

	run := &domain.AnalyticsRun{
		ID:         uuid.NewString(),
		SourceType: domain.AnalyticsSourceCrime,
		SourceID:   "crime",
		ExecutedBy: executedBy,
		ExecutedAt: time.Now().UTC(),
		Status:     "COMPLETED",
	}

	if err := s.analyticsRepo.CreateAnalyticsRun(run); err != nil {
		return nil, nil, err
	}

	total := 0
	byType := make(map[string]int)

	for _, record := range records {
		total += record.Count
		key := strings.TrimSpace(record.CrimeType)
		if key == "" {
			key = "UNKNOWN"
		}
		byType[key] += record.Count
	}

	results := []domain.AggregationResult{
		{
			ID:             uuid.NewString(),
			AnalyticsRunID: run.ID,
			MetricName:     "crimeTotalCount",
			MetricValue:    fmt.Sprintf("%d", total),
			CreatedAt:      time.Now().UTC(),
		},
	}

	for crimeType, count := range byType {
		results = append(results, domain.AggregationResult{
			ID:             uuid.NewString(),
			AnalyticsRunID: run.ID,
			MetricName:     "crimeType:" + crimeType,
			MetricValue:    fmt.Sprintf("%d", count),
			CreatedAt:      time.Now().UTC(),
		})
	}

	if err := s.analyticsRepo.SaveAggregationResults(results); err != nil {
		return nil, nil, err
	}

	return run, results, nil
}

// RunResidenceAnalytics aggregates imported residence statistics.
func (s *AnalyticsService) RunResidenceAnalytics(executedBy string) (*domain.AnalyticsRun, []domain.AggregationResult, error) {
	executedBy = strings.TrimSpace(executedBy)
	if executedBy == "" {
		return nil, nil, errors.New("executedBy is required")
	}

	records, err := s.violationRepo.ListResidenceStatistics()
	if err != nil {
		return nil, nil, err
	}

	run := &domain.AnalyticsRun{
		ID:         uuid.NewString(),
		SourceType: domain.AnalyticsSourceResidence,
		SourceID:   "residence",
		ExecutedBy: executedBy,
		ExecutedAt: time.Now().UTC(),
		Status:     "COMPLETED",
	}

	if err := s.analyticsRepo.CreateAnalyticsRun(run); err != nil {
		return nil, nil, err
	}

	totalPopulation := 0
	byRegion := make(map[string]int)

	for _, record := range records {
		totalPopulation += record.Population
		region := strings.TrimSpace(record.Region)
		if region == "" {
			region = "UNKNOWN"
		}
		byRegion[region] += record.Population
	}

	results := []domain.AggregationResult{
		{
			ID:             uuid.NewString(),
			AnalyticsRunID: run.ID,
			MetricName:     "residencePopulationTotal",
			MetricValue:    fmt.Sprintf("%d", totalPopulation),
			CreatedAt:      time.Now().UTC(),
		},
	}

	for region, count := range byRegion {
		results = append(results, domain.AggregationResult{
			ID:             uuid.NewString(),
			AnalyticsRunID: run.ID,
			MetricName:     "residenceRegion:" + region,
			MetricValue:    fmt.Sprintf("%d", count),
			CreatedAt:      time.Now().UTC(),
		})
	}

	if err := s.analyticsRepo.SaveAggregationResults(results); err != nil {
		return nil, nil, err
	}

	return run, results, nil
}

func (s *AnalyticsService) ListAnalyticsRuns() ([]domain.AnalyticsRun, error) {
	return s.analyticsRepo.ListAnalyticsRuns()
}

func (s *AnalyticsService) GetAnalyticsRunDetails(runID string) (*domain.AnalyticsRun, []domain.AggregationResult, error) {
	run, err := s.analyticsRepo.FindAnalyticsRunByID(runID)
	if err != nil {
		return nil, nil, ErrAnalyticsRunNotFound
	}

	results, err := s.analyticsRepo.ListAggregationResultsByRunID(runID)
	if err != nil {
		return nil, nil, err
	}

	return run, results, nil
}

func (s *AnalyticsService) GenerateReport(title string, reportType domain.ReportType, sourceID, generatedBy string) (*domain.Report, error) {
	title = strings.TrimSpace(title)
	sourceID = strings.TrimSpace(sourceID)
	generatedBy = strings.TrimSpace(generatedBy)

	if title == "" {
		return nil, errors.New("report title is required")
	}
	if sourceID == "" {
		return nil, errors.New("sourceId is required")
	}
	if generatedBy == "" {
		return nil, errors.New("generatedBy is required")
	}

	content := s.buildReportContent(reportType, sourceID)

	report := &domain.Report{
		ID:          uuid.NewString(),
		Title:       title,
		Type:        reportType,
		SourceID:    sourceID,
		Content:     content,
		GeneratedBy: generatedBy,
		GeneratedAt: time.Now().UTC(),
	}

	if err := s.analyticsRepo.CreateReport(report); err != nil {
		return nil, err
	}

	return report, nil
}

func (s *AnalyticsService) ListReports() ([]domain.Report, error) {
	return s.analyticsRepo.ListReports()
}

func (s *AnalyticsService) GetReportByID(reportID string) (*domain.Report, error) {
	report, err := s.analyticsRepo.FindReportByID(reportID)
	if err != nil {
		return nil, ErrReportNotFound
	}
	return report, nil
}

// SendReportToMUP pushes the final report to the MUP service over HTTP (UC 7) and records
// the dispatch outcome. The dispatch row is persisted whether the call succeeds or fails.
func (s *AnalyticsService) SendReportToMUP(reportID, bearer string) (*domain.ReportDispatch, error) {
	report, err := s.analyticsRepo.FindReportByID(reportID)
	if err != nil {
		return nil, ErrReportNotFound
	}

	status := domain.ReportDispatchSent
	var sendErr error
	if s.mupClient != nil {
		sendErr = s.mupClient.SendReport(bearer, report)
		if sendErr != nil {
			status = domain.ReportDispatchFailed
		}
	} else {
		status = domain.ReportDispatchFailed
		sendErr = errors.New("MUP integration client is not configured")
	}

	now := time.Now().UTC()
	dispatch := &domain.ReportDispatch{
		ID:           uuid.NewString(),
		ReportID:     report.ID,
		Target:       "MUP",
		Status:       status,
		DispatchedAt: &now,
	}

	if err := s.analyticsRepo.CreateReportDispatch(dispatch); err != nil {
		return nil, err
	}

	if sendErr != nil {
		return dispatch, sendErr
	}

	return dispatch, nil
}

func (s *AnalyticsService) BuildDashboard() (*domain.DashboardView, error) {
	reports, err := s.analyticsRepo.ListReports()
	if err != nil {
		return nil, err
	}

	runs, err := s.analyticsRepo.ListAnalyticsRuns()
	if err != nil {
		return nil, err
	}

	violations, err := s.violationRepo.ListViolations()
	if err != nil {
		return nil, err
	}

	widgets := []domain.DashboardWidget{
		{
			ID:        uuid.NewString(),
			Title:     "Broj analytics run-ova",
			Value:     fmt.Sprintf("%d", len(runs)),
			ChartType: "STAT",
		},
		{
			ID:        uuid.NewString(),
			Title:     "Broj generisanih izveštaja",
			Value:     fmt.Sprintf("%d", len(reports)),
			ChartType: "STAT",
		},
		{
			ID:        uuid.NewString(),
			Title:     "Broj importovanih saobraćajnih zapisa",
			Value:     fmt.Sprintf("%d", len(violations)),
			ChartType: "STAT",
		},
	}

	return &domain.DashboardView{
		Title:   "ZZS Analytics Dashboard",
		Widgets: widgets,
	}, nil
}

func (s *AnalyticsService) buildReportContent(reportType domain.ReportType, sourceID string) string {
	now := time.Now().UTC().Format(time.RFC3339)

	switch reportType {
	case domain.ReportSurveyAnalysis:
		return fmt.Sprintf("Survey analysis report\nSourceID: %s\nGeneratedAt: %s", sourceID, now)
	case domain.ReportTrafficSafety:
		return fmt.Sprintf("Traffic safety report\nSourceID: %s\nGeneratedAt: %s", sourceID, now)
	case domain.ReportCrimeStatistics:
		return fmt.Sprintf("Crime statistics report\nSourceID: %s\nGeneratedAt: %s", sourceID, now)
	case domain.ReportResidenceStatistics:
		return fmt.Sprintf("Residence statistics report\nSourceID: %s\nGeneratedAt: %s", sourceID, now)
	default:
		return fmt.Sprintf("Generic analytics report\nSourceID: %s\nGeneratedAt: %s", sourceID, now)
	}
}
