import React, { useContext, useEffect, useMemo, useState } from 'react'
import { AuthContext } from '../auth/context/AuthContext'
import { MUPApi } from '../api/mup.api'
import { canScheduleAppointment, getRequestDisplayName, FINE_PAYMENT_TYPE } from '../shared/utils/requestWorkflow'
import { getAvailableSlots, formatTimeSlot, getNextAvailableDates, formatDateForDisplay, formatDateInputValue } from '../shared/utils/appointmentUtils'
import '../styles/dashboard.css'

const STATUS_LABEL: Record<string, string> = {
  SCHEDULED: 'Zakazan',
  CONFIRMED: 'Potvrđen',
  CANCELLED: 'Otkazan',
}

const parseLocalDate = (value: string): Date => {
  const [year, month, day] = value.split('-').map(Number)
  return new Date(year, month - 1, day, 0, 0, 0, 0)
}

export default function Appointments() {
  const auth = useContext(AuthContext)
  const isCitizen = auth?.user?.role === 'CITIZEN'

  const [citizens, setCitizens] = useState<any[]>([])
  const [selectedCitizenId, setSelectedCitizenId] = useState('')
  const [requests, setRequests] = useState<any[]>([])
  const [payments, setPayments] = useState<any[]>([])
  const [appointments, setAppointments] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [submitError, setSubmitError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [form, setForm] = useState({ requestId: '', selectedDate: '', selectedTime: '', policeStation: '' })

  const loadRequests = async () => {
    try {
      const res = await MUPApi.listRequests()
      setRequests(Array.isArray(res.data) ? res.data : [])
    } catch {
      setRequests([])
    }
  }

  const loadAppointments = async () => {
    setLoading(true)
    setError('')
    try {
      const citizenFilter = isCitizen ? undefined : undefined
      const res = await MUPApi.listAppointments(citizenFilter)
      setAppointments(Array.isArray(res.data) ? res.data : [])
    } catch (err: any) {
      setError(err?.response?.data?.error || 'Greška pri učitavanju termina')
      setAppointments([])
    } finally {
      setLoading(false)
    }
  }

  const loadPayments = async () => {
    try {
      const res = await MUPApi.listPayments()
      setPayments(Array.isArray(res.data) ? res.data : [])
    } catch {
      setPayments([])
    }
  }

  useEffect(() => {
    const loadCitizens = async () => {
      if (isCitizen) {
        setSelectedCitizenId(auth?.user?.id || '')
        return
      }
      try {
        const res = await MUPApi.listCitizens()
        const list = Array.isArray(res.data) ? res.data : []
        setCitizens(list)
        if (list.length > 0) setSelectedCitizenId(list[0].id)
      } catch {
        setCitizens([])
      }
    }
    loadCitizens()
  }, [isCitizen, auth?.user?.id])

  useEffect(() => {
    loadRequests()
    loadPayments()
    loadAppointments()
  }, [selectedCitizenId])

  const paymentByRequestId = useMemo(() => Object.fromEntries(payments.map((payment) => [payment.requestId ?? payment.request_id, payment])), [payments])
  const appointmentByRequestId = useMemo(() => Object.fromEntries(appointments.map((appointment) => [appointment.requestId ?? appointment.request_id, appointment])), [appointments])
  const requestById = useMemo(() => Object.fromEntries(requests.map((request) => [request.id, request])), [requests])

  const requestOptions = useMemo(() => {
    const filtered = isCitizen
      ? requests
      : !selectedCitizenId
        ? []
        : requests.filter((request) => (request.citizenId ?? request.citizen_id) === selectedCitizenId)

    return filtered.filter((request) => canScheduleAppointment(request, paymentByRequestId[request.id], appointmentByRequestId[request.id]))
  }, [requests, isCitizen, selectedCitizenId, paymentByRequestId, appointmentByRequestId])

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    setSubmitError('')

    if (!form.requestId || !form.selectedDate || !form.selectedTime || !form.policeStation.trim()) {
      setSubmitError('Izaberite zahtev, datum, vreme i stanicu')
      return
    }

    const targetCitizenId = isCitizen ? (auth?.user?.id || '') : selectedCitizenId
    if (!targetCitizenId) {
      setSubmitError('Građanin nije izabran')
      return
    }

    // Combine date and time
    const dateTimeParts = form.selectedDate.split('-')
    const timeParts = form.selectedTime.split(':')
    const appointmentDate = new Date(
      parseInt(dateTimeParts[0]),
      parseInt(dateTimeParts[1]) - 1,
      parseInt(dateTimeParts[2]),
      parseInt(timeParts[0]),
      parseInt(timeParts[1]),
      0
    )

    setSubmitting(true)
    try {
      await MUPApi.createAppointment({
        citizenId: targetCitizenId,
        requestId: form.requestId,
        dateTime: appointmentDate.toISOString(),
        policeStation: form.policeStation.trim(),
      })
      setForm({ requestId: '', selectedDate: '', selectedTime: '', policeStation: '' })
      await loadAppointments()
    } catch (err: any) {
      setSubmitError(err?.response?.data?.error || err?.message || 'Greška pri zakazivanju termina')
    } finally {
      setSubmitting(false)
    }
  }

  const handleCancel = async (id: string) => {
    try {
      await MUPApi.cancelAppointment(id)
      await loadAppointments()
    } catch (err: any) {
      setError(err?.response?.data?.error || 'Greška pri otkazivanju termina')
    }
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📅 Termini</h1>
        <p>Zakazivanje i upravljanje terminima</p>
      </div>

      {isCitizen && (
        <div className="table-container" style={{ maxWidth: '820px' }}>
          <div className="table-header"><h2>Zakazivanje termina</h2></div>
          <form className="page-form" onSubmit={handleCreate}>
            {submitError && <div className="alert alert-error">{submitError}</div>}

            <div className="form-row">
              <div className="form-group">
                <label className="form-label">Zahtev *</label>
                <select className="form-select" value={form.requestId} onChange={(e) => setForm((p) => ({ ...p, requestId: e.target.value }))}>
                  <option value="">— Izaberi zahtev —</option>
                  {requestOptions.map((r) => (
                    <option key={r.id} value={r.id}>
                      {getRequestDisplayName(r)} • plaćeno • {r.status}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            <div className="form-row">
              <div className="form-group">
                <label className="form-label">Datum *</label>
                <select className="form-select" value={form.selectedDate} onChange={(e) => setForm((p) => ({ ...p, selectedDate: e.target.value, selectedTime: '' }))}>
                  <option value="">— Izaberi datum —</option>
                  {getNextAvailableDates().map((date) => {
                    const dateStr = formatDateInputValue(date)
                    return (
                      <option key={dateStr} value={dateStr}>
                        {formatDateForDisplay(date)}
                      </option>
                    )
                  })}
                </select>
              </div>

              <div className="form-group">
                <label className="form-label">Vreme *</label>
                <select className="form-select" value={form.selectedTime} onChange={(e) => setForm((p) => ({ ...p, selectedTime: e.target.value }))} disabled={!form.selectedDate}>
                  <option value="">— Izaberi vreme —</option>
                  {form.selectedDate && getAvailableSlots(parseLocalDate(form.selectedDate), appointments).map((slot) => (
                    <option key={slot.toISOString()} value={`${String(slot.getHours()).padStart(2, '0')}:${String(slot.getMinutes()).padStart(2, '0')}`}>
                      {formatTimeSlot(slot)}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            <div className="alert alert-info" style={{ marginTop: '12px' }}>
              Slobodna vremenska okna su označena. Radno vreme: 08:00-18:00 sa razmakom od 30 minuta između termina.
            </div>

            <div className="form-group">
              <label className="form-label">Policijska stanica *</label>
              <input className="form-input" value={form.policeStation} onChange={(e) => setForm((p) => ({ ...p, policeStation: e.target.value }))} placeholder="Npr. Policijska uprava Beograd" />
            </div>

            <div>
              <button className="btn btn-primary" type="submit" disabled={submitting}>{submitting ? 'Zakazivanje...' : '+ Zakaži termin'}</button>
            </div>
          </form>
        </div>
      )}

      <div className="table-container">
        <div className="table-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h2>Zakazani termini ({appointments.length})</h2>
          <button className="btn btn-secondary btn-sm" onClick={loadAppointments}>Osveži</button>
        </div>

        {error && <div className="alert alert-error" style={{ margin: '12px 20px' }}>{error}</div>}

        {loading ? (
          <div className="loading">Učitavanje termina...</div>
        ) : appointments.length === 0 ? (
          <div className="empty-state">
            <div className="empty-state-icon">📅</div>
            <div className="empty-state-text">Nema zakazanih termina</div>
          </div>
        ) : (
          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>Tip zahteva</th>
                  <th>Datum i vreme</th>
                  <th>Policijska stanica</th>
                  <th>Status</th>
                  <th>Akcija</th>
                </tr>
              </thead>
              <tbody>
                {appointments.map((a) => (
                  <tr key={a.id}>
                    <td>{getRequestDisplayName(requestById[a.requestId ?? a.request_id])}</td>
                    <td>{a.dateTime ? new Date(a.dateTime).toLocaleString('sr-RS') : '-'}</td>
                    <td>{a.policeStation ?? '-'}</td>
                    <td>
                      <span className={`status-badge status-${(a.status || 'scheduled').toLowerCase()}`}>
                        {STATUS_LABEL[a.status] ?? a.status ?? '—'}
                      </span>
                    </td>
                    <td>
                      {isCitizen && (
                        requestById[a.requestId ?? a.request_id]?.type === FINE_PAYMENT_TYPE
                          ? <span className="empty-state-subtext">Obavezan — bez otkazivanja</span>
                          : <button className="btn btn-danger btn-sm" onClick={() => handleCancel(a.id)}>Otkaži</button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}
