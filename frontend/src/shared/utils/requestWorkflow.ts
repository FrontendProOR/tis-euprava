export const REQUEST_TYPE_OPTIONS = [
  { value: 'ID_CARD', label: 'Lična karta' },
  { value: 'PASSPORT', label: 'Pasoš' },
  { value: 'DRIVER_LICENSE', label: 'Vozačka dozvola' },
  { value: 'RESIDENCE_CHANGE', label: 'Prijava promene prebivališta' },
  { value: 'CITIZENSHIP_REQUEST', label: 'Podnošenje zahteva za državljanstvo' },
]

export const REQUEST_STATUS_LABELS: Record<string, string> = {
  SUBMITTED: 'Podnet',
  IN_PROCESS: 'U obradi',
  APPROVED: 'Odobren',
  REJECTED: 'Odbijen',
}

export const REQUEST_FEES: Record<string, number> = {
  ID_DOCUMENT_REQUEST: 1200,
  RESIDENCE_CHANGE: 1000,
  CITIZENSHIP_REQUEST: 3500,
  PASSPORT: 5000,
  ID_CARD: 1200,
  DRIVER_LICENSE: 3200,
  DRIVING_LICENSE: 3200,
  BIRTH_CERTIFICATE: 700,
}

export const getRequestDisplayName = (request: any) => {
  if (!request) return '-'
  const typeLabel = formatRequestType(request.type)
  const firstName = request.firstName ?? request.first_name ?? ''
  const lastName = request.lastName ?? request.last_name ?? ''
  const fullName = [firstName, lastName].filter(Boolean).join(' ')
  return fullName ? `${typeLabel} - ${fullName}` : typeLabel
}

export const FINE_PAYMENT_TYPE = 'PLACANJE_KAZNE'

export const formatRequestType = (type?: string) => {
  if (!type) return '-'
  if (type === FINE_PAYMENT_TYPE) return 'Plaćanje kazne'
  return REQUEST_TYPE_OPTIONS.find((item) => item.value === type)?.label ?? type
}

export const getRequestFee = (type?: string) => {
  if (!type) return null
  return REQUEST_FEES[type] ?? null
}

export const formatCurrency = (amount?: number | null) => {
  if (amount == null) return '-'
  return `${Number(amount).toLocaleString('sr-RS')} RSD`
}

export const generateReferencePreview = (requestId?: string) => {
  if (!requestId) return ''
  return `MUP-${new Date().toISOString().slice(0, 10).replace(/-/g, '')}-${requestId.slice(0, 8).toUpperCase()}`
}

export const canPayRequest = (request: any, payment?: any) => {
  if (!request) return false
  if (request.status === 'REJECTED') return false
  if (payment?.status === 'PAID') return false
  return getRequestFee(request.type) != null
}

export const canScheduleAppointment = (request: any, payment?: any, appointment?: any) => {
  if (!request) return false
  if (request.status !== 'IN_PROCESS') return false
  if (payment?.status !== 'PAID') return false
  if (appointment && appointment.status !== 'CANCELLED') return false
  return true
}

export const canApproveRequest = (request: any, payment?: any, appointment?: any) => {
  if (!request) return false
  if (request.status !== 'IN_PROCESS') return false
  if (request.status === 'REJECTED') return false
  if (payment?.status !== 'PAID') return false
  if (!appointment || appointment.status === 'CANCELLED') return false
  return true
}

export const canMoveRequestToInProcess = (request: any) => request?.status === 'SUBMITTED'

export const canRejectRequest = (request: any) => request?.status !== 'REJECTED' && request?.status !== 'APPROVED'

export const canCitizenRejectRequest = (request: any) => request?.status !== 'REJECTED' && request?.status !== 'APPROVED'

export const getNextStepText = (request: any, payment?: any, appointment?: any) => {
  if (!request) return '-'
  if (request.type === FINE_PAYMENT_TYPE) return 'Kazna plaćena'
  if (request.status === 'REJECTED') return 'Zahtev je odbijen'
  if (request.status === 'APPROVED') return payment?.status === 'PAID' ? 'Sertifikat je dostupan' : 'Čeka se uplata'
  if (payment?.status !== 'PAID') return 'Potrebno je izvršiti uplatu'
  if (!appointment || appointment.status === 'CANCELLED') return 'Potrebno je zakazati termin'
  return 'Službenik može da obradi zahtev'
}

export const canDownloadCertificate = (request: any, payment?: any) => {
  if (request?.type === FINE_PAYMENT_TYPE) return false
  return request?.status === 'APPROVED' && payment?.status === 'PAID'
}