import { createHttpClient } from './http'
import { API_CONFIG } from '../config/env'

const http = createHttpClient(API_CONFIG.ZZS)

export interface ZZSHealth {
  status: string
  service?: string
  timestamp?: string
}

export interface ZZSOverview {
  citizens: number
  requests: number
  appointments: number
  payments: number
  certificates: number
  approvedRequests: number
  submittedRequests: number
  inProcessRequests: number
  rejectedRequests: number
}

export interface ZZSRequestsByType {
  type: string
  count: number
}

export type QuestionType = 'TEXT' | 'NUMBER' | 'SINGLE_CHOICE' | 'MULTI_CHOICE' | 'BOOLEAN'

export interface SurveyQuestion {
  id?: string
  surveyId?: string
  text: string
  type: QuestionType
  required: boolean
  orderIndex: number
  options?: string[]
  minValue?: number | null
  maxValue?: number | null
}

export interface Survey {
  id: string
  title: string
  description: string
  status: 'DRAFT' | 'ACTIVE' | 'CLOSED'
  createdBy: string
  createdAt: string
  closedAt?: string
}

export interface SurveySample {
  id: string
  surveyId: string
  targetPopulation: string
  sampleSize: number
  selectionMethod: string
  createdAt: string
}

export interface SampleSegment {
  id?: string
  sampleId?: string
  name: string
  description: string
  criteria: string
}

export interface SampleStratum {
  id?: string
  sampleId?: string
  name: string
  description: string
  weight: number
}

export interface SurveyResponsePayload {
  respondentEmail: string
  metadata: {
    region?: string
    municipality?: string
    ageGroup?: string
    gender?: string
  }
  answers: Array<{ questionId: string; value: string }>
}

export interface AnalyticsRun {
  id: string
  sourceType: string
  sourceId: string
  executedBy: string
  executedAt: string
  status: string
}

export interface AggregationResult {
  id: string
  analyticsRunId: string
  metricName: string
  metricValue: string
  createdAt: string
}

export interface Report {
  id: string
  title: string
  type: string
  sourceId: string
  content: string
  generatedBy: string
  generatedAt: string
}

export interface DashboardWidget {
  id: string
  title: string
  value: string
  chartType: string
}

export interface DashboardView {
  title: string
  widgets: DashboardWidget[]
}

export interface SurveyResponse {
  id: string
  surveyId: string
  anonymousToken: string
  respondentEmail?: string
  submittedAt: string
  valid: boolean
  anonymized: boolean
}

export interface MUPImportBatch {
  id: string
  dataType: string
  importedBy: string
  importedAt: string
  source: string
}

export interface ViolationRecord {
  id: string
  violationType: string
  region: string
  municipality: string
  count: number
  referenceDate: string
  importedAt: string
}

export interface CrimeRecord {
  id: string
  crimeType: string
  region: string
  municipality: string
  count: number
  referenceDate: string
  importedAt: string
}

export interface ResidenceRecord {
  id: string
  region: string
  municipality: string
  population: number
  referenceDate: string
  importedAt: string
}

export interface TrafficSafetyStat {
  id: string
  periodFrom: string
  periodTo: string
  region: string
  totalCount: number
  generatedAt: string
}

export const ZZSApi = {
  getHealth: () => http.get('/health'),
  getIntegrationHealth: () => http.get<ZZSHealth>('/api/integration/health'),
  getOverview: () => http.get<ZZSOverview>('/api/analytics/overview'),
  getByType: () => http.get<ZZSRequestsByType[]>('/api/analytics/by-type'),

  listSurveys: () => http.get<Survey[]>('/api/surveys'),
  createSurvey: (payload: { title: string; description: string; questions: SurveyQuestion[] }) =>
    http.post<Survey>('/api/surveys', payload),
  getSurvey: (surveyId: string) =>
    http.get<{ survey: Survey; questions: SurveyQuestion[] }>(`/api/surveys/${surveyId}`),
  closeSurvey: (surveyId: string) =>
    http.patch<{ id: string; status: string }>(`/api/surveys/${surveyId}/close`),
  sendSurveyByEmail: (surveyId: string, payload: { subject: string; body: string; recipients: string[] }) =>
    http.post(`/api/surveys/${surveyId}/send-email`, payload),
  configureSample: (
    surveyId: string,
    payload: {
      targetPopulation: string
      sampleSize: number
      selectionMethod: string
      segments: SampleSegment[]
      strata: SampleStratum[]
    }
  ) => http.patch<SurveySample>(`/api/surveys/${surveyId}/sample`, payload),
  getSample: (surveyId: string) =>
    http.get<{ sample: SurveySample; segments: SampleSegment[]; strata: SampleStratum[]; checks: Array<{ metricName: string; expectedValue: number; actualValue: number; passed: boolean }> }>(`/api/surveys/${surveyId}/sample`),
  submitSurveyResponse: (surveyId: string, payload: SurveyResponsePayload) =>
    http.post(`/api/surveys/${surveyId}/responses`, payload),
  listSurveyResponses: (surveyId: string) =>
    http.get<SurveyResponse[]>(`/api/surveys/${surveyId}/responses`),
  participatedSurveys: () => http.get<string[]>('/api/surveys/participated'),

  // Pull aggregated data from MUP over the API (server-to-server call happens on the backend).
  importViolations: (from?: string, to?: string) => http.post<MUPImportBatch>('/api/violations', { from, to }),
  listViolations: () => http.get<ViolationRecord[]>('/api/violations'),
  importCrime: (from?: string, to?: string) => http.post<MUPImportBatch>('/api/crime', { from, to }),
  listCrime: () => http.get<CrimeRecord[]>('/api/crime'),
  importResidence: () => http.post<MUPImportBatch>('/api/residence', {}),
  listResidence: () => http.get<ResidenceRecord[]>('/api/residence'),
  generateTrafficSafety: (periodFrom: string, periodTo: string) =>
    http.post<TrafficSafetyStat[]>('/api/traffic-safety', { periodFrom, periodTo }),
  listTrafficSafety: () => http.get<TrafficSafetyStat[]>('/api/traffic-safety'),

  listAnalyticsRuns: () => http.get<AnalyticsRun[]>('/api/analytics'),
  getAnalyticsRun: (runId: string) => http.get<{ run: AnalyticsRun; results: AggregationResult[] }>(`/api/analytics/${runId}`),
  runSurveyAnalytics: (surveyId: string) => http.post<{ run: AnalyticsRun; results: AggregationResult[] }>(`/api/analytics/surveys/${surveyId}/run`),
  runTrafficAnalytics: (periodFrom: string, periodTo: string) =>
    http.post<{ run: AnalyticsRun; results: AggregationResult[] }>('/api/analytics/traffic-safety/run', { periodFrom, periodTo }),
  runCrimeAnalytics: () => http.post<{ run: AnalyticsRun; results: AggregationResult[] }>('/api/analytics/crime/run'),
  runResidenceAnalytics: () => http.post<{ run: AnalyticsRun; results: AggregationResult[] }>('/api/analytics/residence/run'),

  createReport: (payload: { title: string; type: string; sourceId: string }) => http.post<Report>('/api/reports', payload),
  listReports: () => http.get<Report[]>('/api/reports'),
  getReport: (reportId: string) => http.get<Report>(`/api/reports/${reportId}`),
  sendReportToMup: (reportId: string) => http.post(`/api/reports/${reportId}/send-to-mup`),

  getDashboard: () => http.get<DashboardView>('/api/dashboard'),
}
