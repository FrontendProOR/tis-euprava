import { useEffect, useState } from 'react'
import { ZZSApi, type AnalyticsRun, type Report, type AggregationResult } from '../../api/zzs.api'
import ReportView, { parseReportContent } from '../../components/ReportView'
import '../../styles/dashboard.css'

const fmtDateTime = (v?: string) => (v ? new Date(v).toLocaleString('sr-RS') : '—')

export default function ZZSReportsPage() {
  const [runs, setRuns] = useState<AnalyticsRun[]>([])
  const [reports, setReports] = useState<Report[]>([])
  const [runResults, setRunResults] = useState<AggregationResult[]>([])
  const [selectedRunId, setSelectedRunId] = useState('')
  const [selectedReport, setSelectedReport] = useState<Report | null>(null)
  const [dispatchStatus, setDispatchStatus] = useState('')

  const [title, setTitle] = useState('Finalni izvestaj za MUP')
  const [type, setType] = useState('TRAFFIC_SAFETY')
  const [sourceId, setSourceId] = useState('traffic-safety')
  const [trafficFrom, setTrafficFrom] = useState('2026-01-01')
  const [trafficTo, setTrafficTo] = useState('2026-12-31')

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

  const viewRun = async (runId: string) => {
    setSelectedRunId(runId)
    try {
      const res = await ZZSApi.getAnalyticsRun(runId)
      setRunResults(Array.isArray(res.data?.results) ? res.data.results : [])
    } catch {
      setRunResults([])
    }
  }

  const viewReport = async (reportId: string) => {
    try {
      const res = await ZZSApi.getReport(reportId)
      setSelectedReport(res.data)
    } catch {
      setSelectedReport(null)
    }
  }

  const createAndSend = async () => {
    setLoading(true)
    setStatus('', '')
    setDispatchStatus('')
    try {
      const report = await ZZSApi.createReport({ title, type, sourceId }).then((r) => r.data)
      const dispatch = await ZZSApi.sendReportToMup(report.id).then((r) => r.data as { status?: string })
      setDispatchStatus(dispatch?.status || 'SENT')
      await refresh()
      setStatus('Izveštaj je kreiran i poslat MUP-u.')
    } catch {
      setDispatchStatus('FAILED')
      setStatus('', 'Kreiranje/slanje izveštaja nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📈 Analitika i izveštaji</h1>
        <p>Pokretanje analitike nad prikupljenim podacima, generisanje i slanje finalnog izveštaja MUP-u.</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="grid">
        <div className="stat-card"><div className="stat-icon">🧮</div><div className="value">{runs.length}</div><div className="label">Analitički run-ovi</div></div>
        <div className="stat-card"><div className="stat-icon">📄</div><div className="value">{reports.length}</div><div className="label">Generisani izveštaji</div></div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Pokretanje analitike</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group"><label className="form-label">Saobraćaj — period od</label><input className="form-input" type="date" value={trafficFrom} onChange={(e) => setTrafficFrom(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Saobraćaj — period do</label><input className="form-input" type="date" value={trafficTo} onChange={(e) => setTrafficTo(e.target.value)} /></div>
          </div>
          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-secondary" disabled={loading} onClick={() => runOp(() => ZZSApi.runTrafficAnalytics(trafficFrom, trafficTo).then(() => undefined), 'Analiza saobraćaja završena.', 'Analiza saobraćaja nije uspela.')}>Analiza saobraćaja</button>
            <button className="btn btn-secondary" disabled={loading} onClick={() => runOp(() => ZZSApi.runCrimeAnalytics().then(() => undefined), 'Analiza kriminaliteta završena.', 'Analiza kriminaliteta nije uspela.')}>Analiza kriminaliteta</button>
            <button className="btn btn-secondary" disabled={loading} onClick={() => runOp(() => ZZSApi.runResidenceAnalytics().then(() => undefined), 'Analiza prebivališta završena.', 'Analiza prebivališta nije uspela.')}>Analiza prebivališta</button>
            <button className="btn btn-secondary" disabled={loading} onClick={refresh}>Osveži</button>
          </div>
          <div className="empty-state-subtext">
            Analize koriste podatke prethodno preuzete iz MUP-a (stranica „Preuzimanje iz MUP-a"). Ako nema uvezenih podataka, rezultat analize je prazan.
          </div>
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
          <div style={{ display: 'flex', gap: 12, alignItems: 'center', flexWrap: 'wrap' }}>
            <button className="btn btn-primary" disabled={loading} onClick={createAndSend}>Kreiraj i pošalji MUP-u</button>
            {dispatchStatus && (
              <span style={{ fontWeight: 700, color: dispatchStatus === 'SENT' ? '#1a7f37' : '#b42318' }}>
                Status isporuke: {dispatchStatus === 'SENT' ? '✅ Poslato MUP-u' : '⚠️ Neuspešno'}
              </span>
            )}
          </div>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Analitički run-ovi</h2></div>
        <div className="table-wrapper">
          <table>
            <thead><tr><th>Izvor</th><th>Source ID</th><th>Status</th><th>Vreme</th><th></th></tr></thead>
            <tbody>
              {runs.length === 0 ? <tr><td colSpan={5}>Nema pokrenutih analiza.</td></tr> : runs.slice(0, 15).map((r) => (
                <tr key={r.id} style={{ background: r.id === selectedRunId ? 'rgba(0,0,0,0.04)' : undefined }}>
                  <td>{r.sourceType}</td><td>{r.sourceId}</td><td>{r.status}</td><td>{fmtDateTime(r.executedAt)}</td>
                  <td><button className="btn btn-secondary btn-sm" onClick={() => viewRun(r.id)}>Rezultati</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {selectedRunId && (
        <div className="table-container">
          <div className="table-header"><h2>Rezultati analize</h2></div>
          <div className="table-wrapper">
            <table>
              <thead><tr><th>Metrika</th><th>Vrednost</th></tr></thead>
              <tbody>
                {runResults.length === 0 ? <tr><td colSpan={2}>Nema rezultata.</td></tr> : runResults.map((a) => (
                  <tr key={a.id}><td>{a.metricName}</td><td style={{ fontFamily: 'monospace', fontSize: 12 }}>{a.metricValue}</td></tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      <div className="table-container">
        <div className="table-header"><h2>Generisani izveštaji</h2></div>
        <div className="table-wrapper">
          <table>
            <thead><tr><th>Naslov</th><th>Tip</th><th>Datum</th><th></th></tr></thead>
            <tbody>
              {reports.length === 0 ? <tr><td colSpan={4}>Nema izveštaja.</td></tr> : reports.slice(0, 15).map((r) => (
                <tr key={r.id}>
                  <td>{r.title}</td><td>{r.type}</td><td>{fmtDateTime(r.generatedAt)}</td>
                  <td><button className="btn btn-secondary btn-sm" onClick={() => viewReport(r.id)}>Prikaži</button></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {selectedReport && (
        <div className="table-container">
          <div className="table-header"><h2>Sadržaj izveštaja</h2></div>
          <div style={{ padding: '20px 22px' }}>
            {parseReportContent(selectedReport.content)
              ? <ReportView doc={parseReportContent(selectedReport.content)!} />
              : <pre style={{ whiteSpace: 'pre-wrap', fontFamily: 'monospace', fontSize: 13, margin: 0 }}>{selectedReport.content}</pre>}
          </div>
        </div>
      )}
    </div>
  )
}
