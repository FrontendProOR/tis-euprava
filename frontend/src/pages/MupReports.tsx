import { useContext, useEffect, useState } from 'react'
import { AuthContext } from '../auth/context/AuthContext'
import { MUPApi } from '../api/mup.api'
import ReportView, { parseReportContent } from '../components/ReportView'
import '../styles/dashboard.css'

const REPORT_TYPE_LABELS: Record<string, string> = {
  TRAFFIC_SAFETY: 'Bezbednost u saobraćaju',
  CRIME_STATISTICS: 'Kriminalitet',
  RESIDENCE_STATISTICS: 'Prebivalište',
  SURVEY_ANALYSIS: 'Analiza ankete',
}

const fmt = (v?: string) => (v ? new Date(v).toLocaleString('sr-RS') : '—')

export default function MupReports() {
  const auth = useContext(AuthContext)
  const isOfficer = auth?.user?.role === 'MUP_OFFICER'

  const [reports, setReports] = useState<any[]>([])
  const [selected, setSelected] = useState<any>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const refresh = async () => {
    setLoading(true)
    setError('')
    try {
      const r = await MUPApi.listZZSReports()
      setReports(Array.isArray(r.data) ? r.data : [])
    } catch {
      setError('Nije moguće učitati izveštaje.')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    if (isOfficer) refresh()
  }, [isOfficer])

  if (!isOfficer) {
    return (
      <div className="dashboard">
        <div className="dashboard-header"><h1>📑 Izveštaji ZZS-a</h1></div>
        <div className="alert alert-error">Ova stranica je dostupna samo MUP službeniku.</div>
      </div>
    )
  }

  const doc = selected ? parseReportContent(selected.content) : null

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📑 Izveštaji ZZS-a</h1>
        <p>Finalni statistički izveštaji koje je Zavod za statistiku poslao MUP-u.</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}

      <div className="table-container">
        <div className="table-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h2>Primljeni izveštaji ({reports.length})</h2>
          <button className="btn btn-secondary btn-sm" onClick={refresh}>Osveži</button>
        </div>
        {loading ? (
          <div className="loading">Učitavanje...</div>
        ) : (
          <div className="table-wrapper">
            <table>
              <thead>
                <tr><th>Naslov</th><th>Tip</th><th>Primljeno</th><th></th></tr>
              </thead>
              <tbody>
                {reports.length === 0 ? (
                  <tr><td colSpan={4}>Još nema primljenih izveštaja.</td></tr>
                ) : reports.map((r) => (
                  <tr key={r.id} style={{ background: selected?.id === r.id ? 'rgba(0,0,0,0.04)' : undefined }}>
                    <td>{r.title}</td>
                    <td>{REPORT_TYPE_LABELS[r.type] ?? r.type}</td>
                    <td>{fmt(r.receivedAt)}</td>
                    <td><button className="btn btn-secondary btn-sm" onClick={() => setSelected(r)}>Prikaži</button></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      {selected && (
        <div className="table-container">
          <div className="table-header"><h2>Sadržaj izveštaja</h2></div>
          <div style={{ padding: '20px 22px' }}>
            {doc ? <ReportView doc={doc} /> : <pre style={{ whiteSpace: 'pre-wrap', margin: 0 }}>{selected.content}</pre>}
          </div>
        </div>
      )}
    </div>
  )
}
