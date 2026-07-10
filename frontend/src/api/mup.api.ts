import { createHttpClient } from './http'
import { API_CONFIG } from '../config/env'

const http = createHttpClient(API_CONFIG.MUP)

// Citizens
export const MUPApi = {
  listCitizens: () => http.get('/api/citizens'),
  createCitizen: (data: any) => http.post('/api/citizens', data),
  getCitizen: (id: string) => http.get(`/api/citizens/${id}`),
  getCitizenProfile: (userId: string) => http.get(`/api/citizens/profile/${userId}`),
  saveCitizenProfile: (userId: string, data: any) => http.put(`/api/citizens/profile/${userId}`, data),

  // Requests
  listRequests: () => http.get('/api/requests'),
  createRequest: (data: any) => http.post('/api/requests', data),
  getRequest: (id: string) => http.get(`/api/requests/${id}`),
  updateRequestStatus: (id: string, status: string) => http.patch(`/api/requests/${id}/status`, { status }),

  // Appointments
  listAppointments: (citizenId?: string) => http.get('/api/appointments', { params: { citizenId } }),
  createAppointment: (data: any) => http.post('/api/appointments', data),
  cancelAppointment: (id: string) => http.delete(`/api/appointments/${id}`),

  // Payments
  listPayments: () => http.get('/api/payments'),
  pay: (requestId: string, amount: number, reference: string) => http.post('/api/payments', { requestId, amount, reference }),
  getPaymentByRequest: (requestId: string) => http.get('/api/payments', { params: { requestId } }),

  // Certificates
  listCertificates: () => http.get('/api/certificates'),
  getCertificate: (requestId: string) => http.get(`/api/requests/${requestId}/certificate`, { responseType: 'arraybuffer' }),

  // Offenses (violations / crimes)
  listOffenses: (citizenId?: string) => http.get('/api/offenses', { params: { citizenId } }),
  listMyOffenses: () => http.get('/api/offenses/mine'),
  addAggregateOffense: (data: any) => http.post('/api/offenses/aggregate', data),
  addIndividualOffense: (data: any) => http.post('/api/offenses', data),
  payOffense: (id: string) => http.post(`/api/offenses/${id}/pay`),

  // Reports received from ZZS (officer view)
  listZZSReports: () => http.get('/api/zzs-reports'),
}
