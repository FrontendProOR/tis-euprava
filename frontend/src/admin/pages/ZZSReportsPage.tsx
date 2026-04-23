import { useEffect, useState } from 'react'
import { ZZSApi, type AnalyticsRun, type Report } from '../../api/zzs.api'
import '../../styles/dashboard.css'

export default function ZZSReportsPage() {
  const [runs, setRuns] = useState<AnalyticsRun[]>([])
  const [reports, setReports] = useState<Report[]>([])
  const [title, setTitle] = useState('Finalni izvestaj za MUP')
  const [type, setType] = useState('TRAFFIC_SAFETY')
  const [sourceId, setSourceId] = useState('traffic-safety')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const setStatus = (ok: string, err = '') => {
    setSuccess(ok)
    setError(err)
  }

  const refresh = async () => {
    setLoading(true)
    setError('')
    try {
      const [runData, reportData] = await Promise.all([
        ZZSApi.listAnalyticsRuns().then((r) => (Array.isArray(r.data) ? r.data : [])),
        ZZSApi.listReports().then((r) => (Array.isArray(r.data) ? r.data : [])),
      ])
      setRuns(runData)
      setReports(reportData)
    } catch {
      setError('Nije moguce ucitati analitiku i izvestaje.')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    refresh()
  }, [])

  const runOp = async (fn: () => Promise<void>, ok: string, err: string) => {
    setLoading(true)
    setStatus('', '')
    try {
      await fn()
      await refresh()
      setStatus(ok)
    } catch {
      setStatus('', err)
    } finally {
      setLoading(false)
    }
  }

  const createAndSend = async () => {
    await runOp(async () => {
      const report = await ZZSApi.createReport({ title, type, sourceId }).then((r) => r.data)
      await ZZSApi.sendReportToMup(report.id)
    }, 'Izveštaj je kreiran i poslat MUP-u.', 'Kreiranje/slanje izveštaja nije uspelo.')
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📈 Analitika i Izveštaji</h1>
        <p>Stavke 1.5, 1.5.1, 1.5.2, 1.5.3 i 1.7 iz dijagrama.</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="grid">
        <div className="stat-card"><div className="stat-icon">🧮</div><div className="value">{runs.length}</div><div className="label">Analitički run-ovi</div></div>
        <div className="stat-card"><div className="stat-icon">📄</div><div className="value">{reports.length}</div><div className="label">Generisani izveštaji</div></div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Pokretanje analitike</h2></div>
        <div className="page-form" style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
          <button className="btn btn-secondary" disabled={loading} onClick={() => runOp(() => ZZSApi.runCrimeAnalytics().then(() => undefined), 'Analiza kriminaliteta završena.', 'Analiza kriminaliteta nije uspela.')}>Analiza kriminaliteta</button>
          <button className="btn btn-secondary" disabled={loading} onClick={() => runOp(() => ZZSApi.runResidenceAnalytics().then(() => undefined), 'Analiza prebivališta završena.', 'Analiza prebivališta nije uspela.')}>Analiza prebivališta</button>
          <button className="btn btn-secondary" disabled={loading} onClick={refresh}>Osveži</button>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Finalni izveštaj ka MUP-u</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group"><label className="form-label">Naslov</label><input className="form-input" value={title} onChange={(e) => setTitle(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Tip</label>
              <select className="form-input" value={type} onChange={(e) => setType(e.target.value)}>
                <option value="SURVEY_ANALYSIS">SURVEY_ANALYSIS</option>
                <option value="TRAFFIC_SAFETY">TRAFFIC_SAFETY</option>
                <option value="CRIME_STATISTICS">CRIME_STATISTICS</option>
                <option value="RESIDENCE_STATISTICS">RESIDENCE_STATISTICS</option>
              </select>
            </div>
          </div>
          <div className="form-group"><label className="form-label">Source ID</label><input className="form-input" value={sourceId} onChange={(e) => setSourceId(e.target.value)} /></div>
          <button className="btn btn-primary" disabled={loading} onClick={createAndSend}>Kreiraj i pošalji MUP-u</button>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Poslednji izveštaji</h2></div>
        <div className="table-wrapper">
          <table>
            <thead>
              <tr><th>Naslov</th><th>Tip</th><th>Source ID</th><th>Datum</th></tr>
            </thead>
            <tbody>
              {reports.slice(0, 10).map((r) => (
                <tr key={r.id}><td>{r.title}</td><td>{r.type}</td><td>{r.sourceId}</td><td>{new Date(r.generatedAt).toLocaleString()}</td></tr>
              ))}
              {reports.length === 0 && <tr><td colSpan={4}>Nema izveštaja.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
