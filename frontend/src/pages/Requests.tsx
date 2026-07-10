import React, { useContext, useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { AuthContext } from '../auth/context/AuthContext'
import { MUPApi } from '../api/mup.api'
import { canApproveRequest, canCitizenRejectRequest, canMoveRequestToInProcess, canRejectRequest, formatCurrency, formatRequestType, getNextStepText, getRequestFee, getRequestDisplayName, REQUEST_STATUS_LABELS, REQUEST_TYPE_OPTIONS } from '../shared/utils/requestWorkflow'
import '../styles/dashboard.css'

export default function Requests() {
  const auth = useContext(AuthContext)
  const isCitizen = auth?.user?.role === 'CITIZEN'
  const isOfficer = auth?.user?.role === 'MUP_OFFICER'

  const [citizens, setCitizens] = useState<any[]>([])
  const [selectedCitizenId, setSelectedCitizenId] = useState('')
  const [requests, setRequests] = useState<any[]>([])
  const [payments, setPayments] = useState<any[]>([])
  const [appointments, setAppointments] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [submitError, setSubmitError] = useState('')
  const [submitLoading, setSubmitLoading] = useState(false)
  const [statusLoadingId, setStatusLoadingId] = useState('')
  const [form, setForm] = useState({ selectedTypes: [] as string[], reason: '', isUrgent: false })

  const loadRequests = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await MUPApi.listRequests()
      setRequests(Array.isArray(res.data) ? res.data : [])
    } catch (err: any) {
      const status = err?.response?.status
      const message = String(err?.response?.data?.error || err?.response?.data || '').toLowerCase()
      const isMissingProfile = status === 403 && message.includes('forbidden')
      setError(isMissingProfile ? '' : (err?.response?.data?.error || 'Greška pri učitavanju zahteva'))
      setRequests([])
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

  const loadAppointments = async () => {
    try {
      const res = await MUPApi.listAppointments()
      setAppointments(Array.isArray(res.data) ? res.data : [])
    } catch {
      setAppointments([])
    }
  }

  const refreshWorkflowData = async () => {
    await Promise.all([loadRequests(), loadPayments(), loadAppointments()])
  }

  useEffect(() => {
    refreshWorkflowData()
  }, [])

  useEffect(() => {
    if (!isOfficer) return
    const intervalId = window.setInterval(() => {
      refreshWorkflowData()
    }, 3000)
    return () => window.clearInterval(intervalId)
  }, [isOfficer])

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
        if (list.length > 0) {
          setSelectedCitizenId(list[0].id)
        }
      } catch {
        setCitizens([])
      }
    }
    loadCitizens()
  }, [isCitizen, auth?.user?.id])

  const handleTypeToggle = (typeValue: string) => {
    setForm((prev) => {
      const isSelected = prev.selectedTypes.includes(typeValue)
      return {
        ...prev,
        selectedTypes: isSelected
          ? prev.selectedTypes.filter((t) => t !== typeValue)
          : [...prev.selectedTypes, typeValue],
      }
    })
  }

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    setSubmitError('')

    if (form.selectedTypes.length === 0) {
      setSubmitError('Izaberite najmanje jedan tip dokumenta')
      return
    }

    if (!isCitizen && !selectedCitizenId) {
      setSubmitError('Izaberite građanina')
      return
    }

    setSubmitLoading(true)
    try {
      // Submit requests for all selected document types
      const promises = form.selectedTypes.map((type) =>
        MUPApi.createRequest({
          citizenId: selectedCitizenId,
          type: type,
          reason: form.reason.trim(),
          isUrgent: form.isUrgent,
        })
      )
      await Promise.all(promises)
      setForm({ selectedTypes: [], reason: '', isUrgent: false })
      await refreshWorkflowData()
    } catch (err: any) {
      setSubmitError(err?.response?.data?.error || err?.message || 'Greška pri podnošenju zahteva')
    } finally {
      setSubmitLoading(false)
    }
  }

  const paymentByRequestId = useMemo(() => Object.fromEntries(payments.map((payment) => [payment.requestId ?? payment.request_id, payment])), [payments])
  const appointmentByRequestId = useMemo(() => Object.fromEntries(appointments.map((appointment) => [appointment.requestId ?? appointment.request_id, appointment])), [appointments])
  const titleCount = useMemo(() => requests.length, [requests])
  const displayedRequests = useMemo(() => {
    if (!isOfficer) return requests

    const getPriority = (request: any) => {
      const payment = paymentByRequestId[request.id]
      const appointment = appointmentByRequestId[request.id]

      if (canApproveRequest(request, payment, appointment)) return 0
      if (canRejectRequest(request) && request.status === 'IN_PROCESS') return 1
      if (canMoveRequestToInProcess(request)) return 2
      if (request.status === 'APPROVED') return 3
      if (request.status === 'REJECTED') return 4
      return 5
    }

    return [...requests].sort((left, right) => {
      const priorityDiff = getPriority(left) - getPriority(right)
      if (priorityDiff !== 0) return priorityDiff

      const leftTime = new Date(left.submittedAt ?? left.submitted_at ?? 0).getTime()
      const rightTime = new Date(right.submittedAt ?? right.submitted_at ?? 0).getTime()
      return rightTime - leftTime
    })
  }, [requests, isOfficer, paymentByRequestId, appointmentByRequestId])

  const handleStatusUpdate = async (requestId: string, status: string) => {
    setStatusLoadingId(requestId + status)
    setError('')
    try {
      const response = await MUPApi.updateRequestStatus(requestId, status)
      const nextProcessedAt = response?.data?.processedAt ?? null

      setRequests((prev) => prev.map((request) => {
        if (request.id !== requestId) return request
        return {
          ...request,
          status,
          processedAt: nextProcessedAt ?? request.processedAt,
          processed_at: nextProcessedAt ?? request.processed_at,
        }
      }))

      await refreshWorkflowData()
    } catch (err: any) {
      setError(err?.response?.data?.error || err?.message || 'Greška pri promeni statusa')
    } finally {
      setStatusLoadingId('')
    }
  }

  const handleCitizenCancel = async (requestId: string) => {
  setStatusLoadingId(requestId + 'DELETE')
  setError('')
  try {
    await MUPApi.deleteRequest(requestId)
    setRequests((prev) => prev.filter((request) => request.id !== requestId))
    await refreshWorkflowData()
  } catch (err: any) {
    setError(err?.response?.data?.error || err?.message || 'Greška pri otkazivanju zahteva')
  } finally {
    setStatusLoadingId('')
  }
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📋 Zahtevi za dokumente</h1>
        <p>{isOfficer ? 'Pregled svih zahteva i obrada statusa' : 'Podnošenje i pregled statusa zahteva'}</p>
      </div>

      {isCitizen && (
        <div className="alert alert-info" style={{ maxWidth: '760px', marginBottom: '16px' }}>
          Zahtev može da se otkaže samo dok nije odobren. Kada službenik odobri zahtev, ili kada bude izdat sertifikat, otkazivanje više nije moguće.
        </div>
      )}

      {isCitizen && (
        <div className="table-container" style={{ maxWidth: '760px' }}>
          <div className="table-header"><h2>📝 Novi zahtev</h2></div>
          <form className="page-form" onSubmit={handleCreate}>
            {submitError && <div className="alert alert-error">{submitError}</div>}

            <div className="form-group">
              <label className="form-label">Odaberite tip dokumenta * (možete izabrati više)</label>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))', gap: '12px', marginTop: '10px' }}>
                {REQUEST_TYPE_OPTIONS.map((d) => {
                  const isSelected = form.selectedTypes.includes(d.value)
                  const fee = getRequestFee(d.value)
                  return (
                    <div
                      key={d.value}
                      style={{
                        display: 'flex',
                        alignItems: 'center',
                        padding: '12px',
                        border: `2px solid ${isSelected ? 'var(--primary)' : 'var(--border)'}`,
                        borderRadius: '6px',
                        backgroundColor: isSelected ? 'rgba(var(--primary-rgb), 0.1)' : 'transparent',
                        cursor: 'pointer',
                        transition: 'all 0.2s ease',
                      }}
                      onClick={() => handleTypeToggle(d.value)}
                    >
                      <input
                        type="checkbox"
                        id={d.value}
                        checked={isSelected}
                        onChange={() => handleTypeToggle(d.value)}
                        style={{ marginRight: '8px', cursor: 'pointer' }}
                      />
                      <label htmlFor={d.value} style={{ cursor: 'pointer', flex: 1, margin: 0 }}>
                        <div style={{ fontWeight: 500 }}>{d.label}</div>
                        {fee != null && (
                          <div style={{ fontSize: '12px', color: 'var(--text-secondary)', marginTop: '2px' }}>
                            Taksa: <strong>{formatCurrency(fee)}</strong>
                          </div>
                        )}
                      </label>
                    </div>
                  )
                })}
              </div>
              {form.selectedTypes.length > 0 && (
                <div className="alert alert-info" style={{ marginTop: '12px' }}>
                  📊 <strong>Odabrano tipova: {form.selectedTypes.length}</strong>
                  <br />
                  Ukupna taksa: <strong>{formatCurrency(form.selectedTypes.reduce((sum, type) => sum + (getRequestFee(type) || 0), 0))}</strong>
                  <br />
                  Tok obrade: podnošenje zahteva → uplata taksa → zakazivanje termina → obrada od skrane službenika
                </div>
              )}
            </div>

            <div className="form-group">
              <label className="form-label">Dopuna / napomena uz zahtev</label>
              <textarea
                className="form-input"
                rows={3}
                value={form.reason}
                onChange={(e) => setForm((prev) => ({ ...prev, reason: e.target.value }))}
                placeholder="Napišite kratko šta dopunjujete ili objašnjavate"
              />
            </div>

            <div className="form-group" style={{ flexDirection: 'row', alignItems: 'center', gap: '8px' }}>
              <input
                id="urgent-request"
                type="checkbox"
                checked={form.isUrgent}
                onChange={(e) => setForm((prev) => ({ ...prev, isUrgent: e.target.checked }))}
              />
              <label className="form-label" htmlFor="urgent-request" style={{ marginBottom: 0 }}>
                Označi kao hitno
              </label>
            </div>

            <div>
              <button className="btn btn-primary" type="submit" disabled={submitLoading || form.selectedTypes.length === 0}>
                {submitLoading ? '⏳ Slanje zahteva...' : `➕ Podnesi ${form.selectedTypes.length > 0 ? form.selectedTypes.length : ''} zahtev(a)`}
              </button>
            </div>
          </form>
        </div>
      )}

      <div className="table-container">
        <div className="table-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h2>Lista zahteva ({titleCount})</h2>
          <button className="btn btn-secondary btn-sm" onClick={loadRequests}>Osveži</button>
        </div>

        {error && <div className="alert alert-error" style={{ margin: '12px 20px' }}>{error}</div>}

        {loading ? (
          <div className="loading">Učitavanje zahteva...</div>
        ) : requests.length === 0 ? (
          <div className="empty-state">
            <div className="empty-state-icon">📋</div>
            <div className="empty-state-text">Nema zahteva</div>
            <div className="empty-state-subtext">Podnesite prvi zahtev kroz formu iznad</div>
          </div>
        ) : (
          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>Tip</th>
                  <th>Napomena</th>
                  <th>Hitno</th>
                  <th>Taksa</th>
                  <th>Plaćanje</th>
                  <th>Termin</th>
                  <th>Podneto</th>
                  <th>Status</th>
                  <th>Sledeći korak</th>
                  {!isCitizen && <th>Obrada</th>}
                  <th>Detalji</th>
                  {isCitizen && <th>Akcija</th>}
                </tr>
              </thead>
              <tbody>
                {displayedRequests.map((r) => (
                  <tr key={r.id}>
                    <td>{getRequestDisplayName(r)}</td>
                    <td style={{ maxWidth: '240px' }}>
                      {r.documentData?.reason || r.document_data?.reason || '—'}
                    </td>
                    <td>
                      {(r.documentData?.isUrgent || r.document_data?.isUrgent || r.documentData?.is_urgent || r.document_data?.is_urgent)
                        ? <span className="status-badge badge-approved">HITNO</span>
                        : 'Ne'}
                    </td>
                    <td>{formatCurrency(getRequestFee(r.type))}</td>
                    <td>{paymentByRequestId[r.id]?.status === 'PAID' ? 'Plaćeno' : 'Nije plaćeno'}</td>
                    <td>{appointmentByRequestId[r.id] && appointmentByRequestId[r.id]?.status !== 'CANCELLED' ? new Date(appointmentByRequestId[r.id].dateTime ?? appointmentByRequestId[r.id].date_time).toLocaleString('sr-RS') : 'Nije zakazan'}</td>
                    <td>{(r.submittedAt ?? r.submitted_at) ? new Date(r.submittedAt ?? r.submitted_at).toLocaleString('sr-RS') : '-'}</td>
                    <td>
                      <span className={`status-badge badge-${r.status || 'SUBMITTED'}`}>
                        {REQUEST_STATUS_LABELS[r.status] ?? r.status ?? '—'}
                      </span>
                    </td>
                    <td>{getNextStepText(r, paymentByRequestId[r.id], appointmentByRequestId[r.id])}</td>
                    {!isCitizen && (
                      <td>
                        <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
                          {canMoveRequestToInProcess(r) && (
                            <button className="btn btn-secondary btn-sm" disabled={statusLoadingId === r.id + 'IN_PROCESS'} onClick={() => handleStatusUpdate(r.id, 'IN_PROCESS')}>
                              Obrada
                            </button>
                          )}
                          {canApproveRequest(r, paymentByRequestId[r.id], appointmentByRequestId[r.id]) && (
                            <button className="btn btn-primary btn-sm" disabled={statusLoadingId === r.id + 'APPROVED'} onClick={() => handleStatusUpdate(r.id, 'APPROVED')}>
                              Odobri
                            </button>
                          )}
                          {canRejectRequest(r) && (
                            <button className="btn btn-danger btn-sm" disabled={statusLoadingId === r.id + 'REJECTED'} onClick={() => handleStatusUpdate(r.id, 'REJECTED')}>
                              Odbij
                            </button>
                          )}
                        </div>
                      </td>
                    )}
                    <td>
                      <Link to={`/requests/${r.id}`} className="btn btn-secondary btn-sm" style={{ textDecoration: 'none', display: 'inline-block' }}>
                        Istorija
                      </Link>
                    </td>
                    {isCitizen && (
                      <td>
                        <div style={{ display: 'flex', gap: '8px', flexWrap: 'wrap' }}>
                          {canCitizenRejectRequest(r) && (
                            <button className="btn btn-danger btn-sm" disabled={statusLoadingId === r.id + 'DELETE'} onClick={() => handleCitizenCancel(r.id)}>
                              Otkaži
                            </button>
                          )}
                        </div>
                      </td>
                    )}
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
