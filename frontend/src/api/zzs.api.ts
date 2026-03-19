import { createHttpClient } from './http'
import { API_CONFIG } from '../config/env'

const http = createHttpClient(API_CONFIG.ZZS)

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

export const ZZSApi = {
  getHealth: () => http.get('/health'),
  getOverview: () => http.get<ZZSOverview>('/api/analytics/overview'),
  getByType: () => http.get<ZZSRequestsByType[]>('/api/analytics/by-type'),
}
