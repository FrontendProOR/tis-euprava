import React, { useEffect, useState } from 'react'
import { MUPApi } from '../api/mup.api'
import { canDownloadCertificate, getRequestDisplayName } from '../shared/utils/requestWorkflow'
import '../styles/dashboard.css'

export default function Certificates() {
  const [certificates, setCertificates] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [downloadError, setDownloadError] = useState('')
  const [requests, setRequests] = useState<any[]>([])
  const [payments, setPayments] = useState<any[]>([])

  const loadCertificates = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await MUPApi.listCertificates()
      setCertificates(Array.isArray(res.data) ? res.data : [])
    } catch (err: any) {
      const status = err?.response?.status
      const message = String(err?.response?.data?.error || err?.response?.data || '').toLowerCase()
      const isMissingProfile = status === 403 && message.includes('forbidden')
      setError(isMissingProfile ? '' : 'Greška pri učitavanju sertifikata')
      setCertificates([])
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

  const loadPayments = async () => {
    try {
      const res = await MUPApi.listPayments()
      setPayments(Array.isArray(res.data) ? res.data : [])
    } catch {
      setPayments([])
    }
  }

  const refreshAll = async () => {
    await Promise.all([loadCertificates(), loadRequests(), loadPayments()])
  }

  useEffect(() => {
    refreshAll()
  }, [])

  const paymentByRequestId = Object.fromEntries(payments.map((payment) => [payment.requestId ?? payment.request_id, payment]))
  const requestById = Object.fromEntries(requests.map((request) => [request.id, request]))
  const certificateRequestIds = new Set(certificates.map((certificate) => certificate.requestId ?? certificate.request_id))
  const eligibleRequests = requests.filter((request) => canDownloadCertificate(request, paymentByRequestId[request.id]) && !certificateRequestIds.has(request.id))

  const downloadCertificate = async (requestId: string) => {
    setDownloadError('')
    try {
      const res = await MUPApi.getCertificate(requestId)
      const blob = new Blob([res.data], { type: 'application/pdf' })
      const url = window.URL.createObjectURL(blob)
      const a = document.createElement('a')
      a.href = url
      a.download = `uverenje-${requestId}.pdf`
      a.click()
      window.URL.revokeObjectURL(url)
    } catch {
      setDownloadError('Preuzimanje sertifikata nije uspelo')
    }
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📜 Sertifikati</h1>
        <p>Pregled i preuzimanje izdatih elektronskih uverenja</p>
      </div>

      <div className="table-container">
        <div className="table-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h2>Izdati sertifikati ({certificates.length})</h2>
          <button className="btn btn-secondary btn-sm" onClick={refreshAll}>Osveži</button>
        </div>

        {error && <div className="alert alert-error" style={{ margin: '12px 20px' }}>{error}</div>}
        {downloadError && <div className="alert alert-warning" style={{ margin: '12px 20px' }}>{downloadError}</div>}

        {loading ? (
          <div className="loading">Učitavanje sertifikata...</div>
        ) : certificates.length === 0 ? (
          <div className="empty-state">
            <div className="empty-state-icon">📜</div>
            <div className="empty-state-text">Nema izdatih sertifikata</div>
            <div className="empty-state-subtext">Sertifikat se izdaje za odobren i plaćen zahtev</div>
          </div>
        ) : (
          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>Sertifikat</th>
                  <th>Zahtev</th>
                  <th>Tip</th>
                  <th>Datum izdavanja</th>
                  <th>Akcija</th>
                </tr>
              </thead>
              <tbody>
                {certificates.map((c, index) => {
                  const requestId = c.requestId ?? c.request_id
                  return (
                  <tr key={c.id}>
                    <td>Uverenje #{index + 1}</td>
                    <td>Zahtev za dokument</td>
                    <td>{getRequestDisplayName(requestById[requestId])}</td>
                    <td>{(c.issuedAt ?? c.issued_at) ? new Date(c.issuedAt ?? c.issued_at).toLocaleDateString('sr-RS') : '-'}</td>
                    <td>
                      <button className="btn btn-primary btn-sm" onClick={() => downloadCertificate(requestId)}>
                        Preuzmi PDF
                      </button>
                    </td>
                  </tr>
                )})}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {eligibleRequests.length > 0 && (
        <div className="table-container">
          <div className="table-header"><h2>Zahtevi spremni za sertifikat</h2></div>
          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>Dokument</th>
                  <th>Tip</th>
                  <th>Akcija</th>
                </tr>
              </thead>
              <tbody>
                {eligibleRequests.map((request) => (
                  <tr key={request.id}>
                    <td>Zahtev za dokument</td>
                    <td>{getRequestDisplayName(request)}</td>
                    <td>
                      <button className="btn btn-primary btn-sm" onClick={() => downloadCertificate(request.id)}>
                        Generiši i preuzmi
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  )
}
