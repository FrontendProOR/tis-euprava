import React, { useContext, useEffect, useMemo, useState } from 'react'
import { MUPApi } from '../api/mup.api'
import { AuthContext } from '../auth/context/AuthContext'
import { canPayRequest, formatCurrency, formatRequestType, generateReferencePreview, getRequestFee, getRequestDisplayName } from '../shared/utils/requestWorkflow'
import '../styles/dashboard.css'

export default function Payments() {
  const auth = useContext(AuthContext)
  const isOfficer = auth?.user?.role === 'MUP_OFFICER'

  const [payments, setPayments] = useState<any[]>([])
  const [requests, setRequests] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const [selectedRequestIds, setSelectedRequestIds] = useState<string[]>([])
  const [payLoading, setPayLoading] = useState(false)
  const [payError, setPayError] = useState('')
  const [paySuccess, setPaySuccess] = useState('')

  const loadPayments = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await MUPApi.listPayments()
      const data = res.data
      if (Array.isArray(data)) setPayments(data)
      else if (data && typeof data === 'object') setPayments([data])
      else setPayments([])
    } catch (err: any) {
      const status = err?.response?.status
      const message = String(err?.response?.data?.error || err?.response?.data || '').toLowerCase()
      const isMissingProfile = status === 403 && message.includes('forbidden')
      setError(isMissingProfile ? '' : (err?.response?.data?.error || 'Greška pri učitavanju plaćanja'))
      setPayments([])
    } finally {
      setLoading(false)
    }
  }

  const loadRequests = async () => {
    try {
      const res = await MUPApi.listRequests()
      setRequests(Array.isArray(res.data) ? res.data : [])
    } catch {
      setRequests([])
    }
  }

  useEffect(() => {
    loadPayments()
    loadRequests()
  }, [])

  const paymentByRequestId = useMemo(() => Object.fromEntries(payments.map((payment) => [payment.requestId ?? payment.request_id, payment])), [payments])
  const requestById = useMemo(() => Object.fromEntries(requests.map((request) => [request.id, request])), [requests])

  const payableRequestOptions = useMemo(() => {
    return requests.filter((request) => canPayRequest(request, paymentByRequestId[request.id]))
  }, [requests, paymentByRequestId])

  const selectedRequests = useMemo(() => {
    return selectedRequestIds.map(id => requests.find(r => r.id === id)).filter(r => r) as any[]
  }, [selectedRequestIds, requests])

  const totalAmount = useMemo(() => {
    return selectedRequests.reduce((sum, req) => sum + (getRequestFee(req.type) || 0), 0)
  }, [selectedRequests])

  const handleToggleRequest = (requestId: string) => {
    setSelectedRequestIds(prev => 
      prev.includes(requestId) 
        ? prev.filter(id => id !== requestId)
        : [...prev, requestId]
    )
  }

  const handlePayAll = async (e: React.FormEvent) => {
    e.preventDefault()
    setPayError('')
    setPaySuccess('')

    if (selectedRequestIds.length === 0) {
      setPayError('Izaberite najmanje jedan zahtev za plaćanje')
      return
    }

    setPayLoading(true)
    let successCount = 0
    let failCount = 0

    for (const requestId of selectedRequestIds) {
      const request = requestById[requestId]
      const fee = getRequestFee(request?.type)
      const reference = generateReferencePreview(requestId)
      if (fee == null) {
        failCount++
        continue
      }
      
      try {
        await MUPApi.pay(requestId, fee, reference)
        successCount++
      } catch (err: any) {
        failCount++
      }
    }

    setPayLoading(false)
    
    if (failCount === 0) {
      setPaySuccess(`✅ Uspešno plaćeno ${successCount} ${successCount === 1 ? 'zahtev' : 'zahteva'}`)
      setSelectedRequestIds([])
      await Promise.all([loadPayments(), loadRequests()])
    } else {
      setPayError(`⚠️ Plaćeno: ${successCount}, Greške: ${failCount}`)
    }
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>💳 Plaćanja</h1>
        <p>{isOfficer ? 'Pregled svih evidentiranih uplata.' : 'Izaberite zahtev, a sistem automatski prikazuje propisanu taksu i referentni broj uplate.'}</p>
      </div>

      {!isOfficer && (
        <div className="table-container" style={{ maxWidth: '820px' }}>
          <div className="table-header"><h2>Plaćanje zahteva</h2></div>
          <form className="page-form" onSubmit={handlePayAll}>
            {payError && <div className="alert alert-error">{payError}</div>}
            {paySuccess && <div className="alert alert-success">{paySuccess}</div>}

            <div className="form-group">
              <label className="form-label">Zahtevi za plaćanje</label>
              <div style={{ display: 'grid', gridTemplateColumns: '1fr', gap: '10px', marginTop: '10px' }}>
                {payableRequestOptions.length === 0 ? (
                  <p style={{ color: 'var(--text-secondary)' }}>Nema zahteva koji se mogu platiti</p>
                ) : (
                  payableRequestOptions.map((request) => (
                    <label key={request.id} style={{ display: 'flex', alignItems: 'center', gap: '10px', padding: '10px', border: '1px solid var(--border-color)', borderRadius: '4px', cursor: 'pointer' }}>
                      <input 
                        type="checkbox" 
                        checked={selectedRequestIds.includes(request.id)}
                        onChange={() => handleToggleRequest(request.id)}
                      />
                      <span style={{ flex: 1 }}>
                        <strong>{getRequestDisplayName(request)}</strong>
                        <span style={{ color: 'var(--text-secondary)', marginLeft: '10px' }}>
                          {formatCurrency(getRequestFee(request.type))} • {request.status}
                        </span>
                      </span>
                    </label>
                  ))
                )}
              </div>
            </div>

            {selectedRequests.length > 0 && (
              <div style={{ padding: '12px', backgroundColor: 'var(--bg-secondary)', borderRadius: '4px', marginBottom: '15px' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '8px' }}>
                  <span>Broj zahteva: <strong>{selectedRequests.length}</strong></span>
                  <span>Ukupan iznos: <strong>{formatCurrency(totalAmount)}</strong></span>
                </div>
                <div style={{ fontSize: '12px', color: 'var(--text-secondary)' }}>
                  Datum uplate: danasnji datum (automatski)
                </div>
              </div>
            )}

            <div>
              <button 
                className="btn btn-primary" 
                type="submit" 
                disabled={payLoading || selectedRequestIds.length === 0}
              >
                {payLoading ? '⏳ Obrada...' : `💳 Plati ${selectedRequestIds.length > 0 ? selectedRequestIds.length + ' zahtev(a)' : ''}`}
              </button>
            </div>
          </form>
        </div>
      )}

      <div className="table-container">
        <div className="table-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h2>Istorija plaćanja ({payments.length})</h2>
          <button className="btn btn-secondary btn-sm" onClick={loadPayments}>Osveži</button>
        </div>

        {error && <div className="alert alert-error" style={{ margin: '12px 20px' }}>{error}</div>}

        {loading ? (
          <div className="loading">Učitavanje plaćanja...</div>
        ) : payments.length === 0 ? (
          <div className="empty-state">
            <div className="empty-state-icon">💳</div>
            <div className="empty-state-text">Nema uplata</div>
          </div>
        ) : (
          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>Tip zahteva</th>
                  <th>Iznos</th>
                  <th>Referenca</th>
                  <th>Status</th>
                  <th>Datum</th>
                </tr>
              </thead>
              <tbody>
                {payments.map((payment) => {
                  const requestId = payment.requestId ?? payment.request_id
                  const requestType = requestById[requestId]?.type
                  return (
                  <tr key={payment.id}>
                    <td>{getRequestDisplayName(requestById[requestId])}</td>
                    <td><strong>{payment.amount != null ? formatCurrency(Number(payment.amount)) : '-'}</strong></td>
                    <td>{payment.reference || '-'}</td>
                    <td>
                      <span className={`status-badge status-${(payment.status || 'pending').toLowerCase()}`}>
                        {payment.status || 'PENDING'}
                      </span>
                    </td>
                    <td>{(payment.paidAt ?? payment.paid_at) ? new Date(payment.paidAt ?? payment.paid_at).toLocaleDateString('sr-RS') : '-'}</td>
                  </tr>
                )})}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}
