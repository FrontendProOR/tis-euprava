import { useEffect, useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { MUPApi } from '../api/mup.api'
import { REQUEST_STATUS_LABELS, formatCurrency, getRequestFee, getNextStepText, getRequestDisplayName } from '../shared/utils/requestWorkflow'
import '../styles/dashboard.css'

export default function RequestDetails() {
  const { id } = useParams()
  const navigate = useNavigate()
  const [request, setRequest] = useState<any>(null)
  const [payment, setPayment] = useState<any>(null)
  const [appointment, setAppointment] = useState<any>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    if (id) {
      loadDetails()
    }
  }, [id])

  const loadDetails = async () => {
    setLoading(true)
    setError('')
    try {
      const [reqRes, payRes, appRes] = await Promise.all([
        MUPApi.getRequest(id!),
        MUPApi.getPaymentByRequest(id!).catch(() => null),
        MUPApi.listAppointments().catch(() => null),
      ])

      setRequest(reqRes.data)
      if (payRes) setPayment(payRes.data)
      
      if (appRes && Array.isArray(appRes.data)) {
        const apt = appRes.data.find((a: any) => (a.requestId === id || a.request_id === id))
        if (apt) setAppointment(apt)
      }
    } catch (err: any) {
      setError(err?.response?.data?.error || 'Nije moguće učitati detalje zahteva')
    } finally {
      setLoading(false)
    }
  }

  if (loading) {
    return (
      <div className="dashboard">
        <div className="loading">📄 Učitavanje detalja zahteva...</div>
      </div>
    )
  }

  if (!request) {
    return (
      <div className="dashboard">
        <div className="dashboard-header">
          <h1>📄 Detalji zahteva</h1>
        </div>
        {error && <div className="alert alert-error">{error}</div>}
        <button className="btn btn-secondary" onClick={() => navigate(-1)}>← Nazad</button>
      </div>
    )
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📄 Detalji zahteva</h1>
        <p style={{ marginTop: '8px' }}>Pregled toka obrade zahteva</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}

      <div className="table-container">
        <div className="table-header"><h2>Osnovni podaci</h2></div>
        <div style={{ padding: '20px', display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(300px, 1fr))', gap: '20px' }}>
          <div>
            <div className="form-label">Tip zahteva</div>
            <div style={{ fontSize: '16px', fontWeight: 500, marginTop: '4px' }}>{getRequestDisplayName(request)}</div>
          </div>
          <div>
            <div className="form-label">Status</div>
            <div style={{ marginTop: '4px' }}>
              <span className={`status-badge badge-${request.status || 'SUBMITTED'}`}>
                {REQUEST_STATUS_LABELS[request.status] || request.status}
              </span>
            </div>
          </div>
          <div>
            <div className="form-label">Taksa</div>
            <div style={{ fontSize: '16px', fontWeight: 500, marginTop: '4px' }}>{formatCurrency(getRequestFee(request.type))}</div>
          </div>
          <div>
            <div className="form-label">Podneto</div>
            <div style={{ fontSize: '14px', marginTop: '4px' }}>
              {request.submittedAt || request.submitted_at
                ? new Date(request.submittedAt || request.submitted_at).toLocaleString('sr-RS')
                : '-'}
            </div>
          </div>
          <div>
            <div className="form-label">Obrađeno</div>
            <div style={{ fontSize: '14px', marginTop: '4px' }}>
              {request.processedAt || request.processed_at
                ? new Date(request.processedAt || request.processed_at).toLocaleString('sr-RS')
                : '-'}
            </div>
          </div>
          <div>
            <div className="form-label">Sledeći korak</div>
            <div style={{ fontSize: '14px', marginTop: '4px', fontWeight: 500 }}>
              {getNextStepText(request, payment, appointment)}
            </div>
          </div>
        </div>
      </div>

      {payment && (
        <div className="table-container" style={{ marginTop: '20px' }}>
          <div className="table-header"><h2>💳 Plaćanje</h2></div>
          <div style={{ padding: '20px', display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))', gap: '20px' }}>
            <div>
              <div className="form-label">Status</div>
              <div style={{ marginTop: '4px' }}>
                <span className={`status-badge badge-${payment.status || 'UNPAID'}`}>
                  {payment.status === 'PAID' ? '✅ Plaćeno' : '❌ Nije plaćeno'}
                </span>
              </div>
            </div>
            <div>
              <div className="form-label">Iznos</div>
              <div style={{ fontSize: '16px', fontWeight: 500, marginTop: '4px' }}>{formatCurrency(payment.amount)}</div>
            </div>
            <div>
              <div className="form-label">Referenca</div>
              <div style={{ fontSize: '12px', fontFamily: 'monospace', marginTop: '4px', wordBreak: 'break-all' }}>
                {payment.reference || '-'}
              </div>
            </div>
            {payment.paidAt || payment.paid_at ? (
              <div>
                <div className="form-label">Datum plaćanja</div>
                <div style={{ fontSize: '14px', marginTop: '4px' }}>
                  {new Date(payment.paidAt || payment.paid_at).toLocaleString('sr-RS')}
                </div>
              </div>
            ) : null}
          </div>
        </div>
      )}

      {appointment && appointment.status !== 'CANCELLED' && (
        <div className="table-container" style={{ marginTop: '20px' }}>
          <div className="table-header"><h2>📅 Zakazani termin</h2></div>
          <div style={{ padding: '20px', display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(250px, 1fr))', gap: '20px' }}>
            <div>
              <div className="form-label">Datum i vreme</div>
              <div style={{ fontSize: '16px', fontWeight: 500, marginTop: '4px' }}>
                {new Date(appointment.dateTime || appointment.date_time).toLocaleString('sr-RS')}
              </div>
            </div>
            <div>
              <div className="form-label">Status</div>
              <div style={{ marginTop: '4px' }}>
                <span className={`status-badge badge-${appointment.status || 'SCHEDULED'}`}>
                  {appointment.status || 'Zakazan'}
                </span>
              </div>
            </div>
            {appointment.notes && (
              <div>
                <div className="form-label">Napomene</div>
                <div style={{ fontSize: '14px', marginTop: '4px' }}>{appointment.notes}</div>
              </div>
            )}
          </div>
        </div>
      )}

      {request.documentData && (
        <div className="table-container" style={{ marginTop: '20px' }}>
          <div className="table-header"><h2>📎 Dodatni podaci</h2></div>
          <div style={{ padding: '20px' }}>
            <pre style={{ background: '#f5f5f5', padding: '12px', borderRadius: '6px', overflow: 'auto', fontSize: '12px', maxHeight: '400px' }}>
              {JSON.stringify(request.documentData, null, 2)}
            </pre>
          </div>
        </div>
      )}

      <div style={{ marginTop: '20px' }}>
        <button className="btn btn-secondary" onClick={() => navigate(-1)}>← Nazad na zahteve</button>
      </div>
    </div>
  )
}
