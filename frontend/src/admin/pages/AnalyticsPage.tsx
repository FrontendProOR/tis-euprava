import { useEffect, useMemo, useState } from 'react'
import { ZZSApi, type ZZSOverview, type ZZSRequestsByType } from '../../api/zzs.api'
import '../../styles/dashboard.css'

const STATUS_ROWS: Array<{ key: keyof ZZSOverview; label: string; color?: 'green' | 'orange' | 'red' }> = [
  { key: 'submittedRequests', label: 'SUBMITTED' },
  { key: 'inProcessRequests', label: 'IN_PROCESS', color: 'orange' },
  { key: 'approvedRequests', label: 'APPROVED', color: 'green' },
  { key: 'rejectedRequests', label: 'REJECTED', color: 'red' },
]

export default function AnalyticsPage() {
  const [overview, setOverview] = useState<ZZSOverview | null>(null)
  const [byType, setByType] = useState<ZZSRequestsByType[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const percent = (value: number, total: number) => (total ? Math.round((value / total) * 100) : 0)

  const maxTypeCount = useMemo(() => byType.reduce((m, i) => Math.max(m, i.count), 0), [byType])

  const load = async () => {
    setLoading(true)
    setError('')
    try {
      const [overviewRes, byTypeRes] = await Promise.all([
        ZZSApi.getOverview(),
        ZZSApi.getByType(),
      ])
      setOverview(overviewRes.data)
      setByType(Array.isArray(byTypeRes.data) ? byTypeRes.data : [])
    } catch {
      setError('Greška pri učitavanju ZZS analitike')
      setOverview(null)
      setByType([])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  if (loading) {
    return <div className="loading">Učitavanje ZZS analitike...</div>
  }

  if (!overview) {
    return (
      <div className="dashboard">
        <div className="dashboard-header">
          <h1>📊 ZZS Analitika</h1>
          <p>Pregled komunikacije i agregiranih podataka</p>
        </div>
        {error && <div className="alert alert-error">{error}</div>}
      </div>
    )
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📊 ZZS Analitika</h1>
        <p>Pregled agregiranih podataka i međuservisne komunikacije MUP ↔ ZZS</p>
      </div>

      {error && <div className="alert alert-warning">{error}</div>}

      <div className="grid">
        <div className="stat-card"><div className="stat-icon">👥</div><div className="value">{overview.citizens}</div><div className="label">Građani</div></div>
        <div className="stat-card"><div className="stat-icon">📋</div><div className="value">{overview.requests}</div><div className="label">Zahtevi</div></div>
        <div className="stat-card accent-orange"><div className="stat-icon">📅</div><div className="value">{overview.appointments}</div><div className="label">Termini</div></div>
        <div className="stat-card accent-green"><div className="stat-icon">💳</div><div className="value">{overview.payments}</div><div className="label">Plaćanja</div></div>
        <div className="stat-card"><div className="stat-icon">📜</div><div className="value">{overview.certificates}</div><div className="label">Sertifikati</div></div>
        <div className="stat-card"><div className="stat-icon">✅</div><div className="value">{percent(overview.approvedRequests, overview.requests)}%</div><div className="label">Stopa odobrenja</div></div>
      </div>

      {/* <div className="table-container">
        <div className="table-header"><h2>Komunikacija sa servisima</h2></div>
        <div style={{ padding: '18px 20px' }}>
          <div className="comm-flow" style={{ marginBottom: '14px' }}>
            <div className="comm-node active">
              <div className="cn-icon">🏛</div>
              <div className="cn-name">MUP Servis</div>
              <div className="cn-sub">izvor podataka</div>
            </div>
            <div className="comm-arrow">→</div>
            <div className="comm-node active">
              <div className="cn-icon">🔗</div>
              <div className="cn-name">API integracija</div>
              <div className="cn-sub">preuzimanje / izveštaji</div>
            </div>
            <div className="comm-arrow">→</div>
            <div className="comm-node active">
              <div className="cn-icon">📊</div>
              <div className="cn-name">ZZS Analitika</div>
              <div className="cn-sub">obrada i KPI</div>
            </div>
          </div>
          <div className="empty-state-subtext" style={{ textAlign: 'left', padding: 0 }}>
            ZZS preko API-ja preuzima agregirane podatke iz MUP servisa (prekršaji, kriminalitet, prebivalište) i vraća finalne izveštaje MUP-u.
          </div>
        </div>
      </div> */}

      <div className="table-container">
        <div className="table-header"><h2>Zahtevi po tipu dokumenta</h2></div>
        <div style={{ padding: '18px 20px', display: 'grid', gap: '14px' }}>
          {byType.length === 0 ? (
            <div className="empty-state" style={{ padding: '12px 0' }}>
              <div className="empty-state-text">Nema podataka po tipu dokumenta</div>
            </div>
          ) : byType.map((row) => {
            const width = maxTypeCount ? Math.max(6, Math.round((row.count / maxTypeCount) * 100)) : 0
            return (
              <div key={row.type}>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 6 }}>
                  <strong>{row.type}</strong>
                  <span>{row.count}</span>
                </div>
                <div className="progress-bar-container">
                  <div className="progress-bar-fill" style={{ width: `${width}%` }} />
                </div>
              </div>
            )
          })}
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Status distribucija zahteva</h2></div>
        <div className="table-wrapper">
          <table>
            <thead>
              <tr>
                <th>Status</th>
                <th>Broj</th>
                <th>Udeo</th>
              </tr>
            </thead>
            <tbody>
              {STATUS_ROWS.map((row) => {
                const count = Number(overview[row.key] || 0)
                const p = percent(count, overview.requests)
                return (
                  <tr key={row.label}>
                    <td><strong>{row.label}</strong></td>
                    <td>{count}</td>
                    <td style={{ minWidth: 180 }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                        <div className="progress-bar-container" style={{ flex: 1 }}>
                          <div className={`progress-bar-fill${row.color ? ` ${row.color}` : ''}`} style={{ width: `${p}%` }} />
                        </div>
                        <span>{p}%</span>
                      </div>
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </div>
      </div>

      <div>
        <button className="btn btn-secondary" onClick={load}>Osveži analitiku</button>
      </div>
    </div>
  )
}
