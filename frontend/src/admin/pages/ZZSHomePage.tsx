import { useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { ZZSApi, type ZZSOverview, type ZZSRequestsByType, type ZZSHealth } from '../../api/zzs.api'
import '../../styles/dashboard.css'

type StatusCard = {
  title: string
  value: string
  hint: string
  tone?: 'green' | 'orange' | 'red'
}

const isOnline = (health?: ZZSHealth | null) => Boolean(health && (health.status === 'ok' || health.status === 'OK'))

export default function ZZSHomePage() {
  const [overview, setOverview] = useState<ZZSOverview | null>(null)
  const [byType, setByType] = useState<ZZSRequestsByType[]>([])
  const [serviceHealth, setServiceHealth] = useState<ZZSHealth | null>(null)
  const [integrationHealth, setIntegrationHealth] = useState<ZZSHealth | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const overviewCards = useMemo<StatusCard[]>(() => {
    if (!overview) return []
    return [
      { title: 'Građani', value: String(overview.citizens), hint: 'Registrovani korisnici' },
      { title: 'Zahtevi', value: String(overview.requests), hint: 'Ukupni ulaz' },
      { title: 'Termini', value: String(overview.appointments), hint: 'Zakazani sastanci', tone: 'orange' },
      { title: 'Plaćanja', value: String(overview.payments), hint: 'Potvrđene transakcije', tone: 'green' },
      { title: 'Sertifikati', value: String(overview.certificates), hint: 'Izdati dokumenti' },
      { title: 'Stopa odobrenja', value: `${overview.requests ? Math.round((overview.approvedRequests / overview.requests) * 100) : 0}%`, hint: 'Odobreni zahtevi', tone: 'green' },
    ]
  }, [overview])

  const load = async () => {
    setLoading(true)
    setError('')
    try {
      const [overviewRes, byTypeRes, healthRes, integrationRes] = await Promise.allSettled([
        ZZSApi.getOverview(),
        ZZSApi.getByType(),
        ZZSApi.getHealth(),
        ZZSApi.getIntegrationHealth(),
      ])

      setOverview(overviewRes.status === 'fulfilled' ? overviewRes.value.data : null)
      setByType(byTypeRes.status === 'fulfilled' && Array.isArray(byTypeRes.value.data) ? byTypeRes.value.data : [])
      setServiceHealth(healthRes.status === 'fulfilled' ? healthRes.value.data : null)
      setIntegrationHealth(integrationRes.status === 'fulfilled' ? integrationRes.value.data : null)

      if (overviewRes.status === 'rejected' && byTypeRes.status === 'rejected') {
        setError('ZZS servis je dostupan, ali analitički podaci nisu učitani.')
      }
    } catch {
      setError('Greška pri učitavanju ZZS servisa')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const maxTypeCount = useMemo(() => byType.reduce((m, item) => Math.max(m, item.count), 0), [byType])

  if (loading) {
    return <div className="loading">Učitavanje ZZS servisa...</div>
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📊 ZZS — Zavod za statistiku</h1>
        <p>Pregled anketa, analitike i integracije sa MUP servisom.</p>
      </div>

      {error && <div className="alert alert-warning">{error}</div>}

      <div className="grid">
        {overviewCards.map((card) => (
          <div key={card.title} className={`stat-card${card.tone ? ` accent-${card.tone}` : ''}`}>
            <div className="stat-icon">{card.title === 'Plaćanja' ? '💳' : card.title === 'Termini' ? '📅' : card.title === 'Sertifikati' ? '📜' : card.title === 'Građani' ? '👥' : card.title === 'Zahtevi' ? '📋' : '✅'}</div>
            <div className="value">{card.value}</div>
            <div className="label">{card.title}</div>
            <div className="empty-state-subtext" style={{ marginTop: 4 }}>{card.hint}</div>
          </div>
        ))}
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Status sistema</h2></div>
        <div className="page-form" style={{ gap: 12 }}>
          <div className="form-row">
            <div className="card" style={{ padding: 16 }}>
              <div className="section-label">ZZS servis</div>
              <div style={{ marginTop: 8, fontWeight: 700, color: isOnline(serviceHealth) ? '#1a7f37' : '#b42318' }}>
                {isOnline(serviceHealth) ? '🟢 Povezano' : '🔴 Nedostupno'}
              </div>
            </div>
            <div className="card" style={{ padding: 16 }}>
              <div className="section-label">MUP integracija</div>
              <div style={{ marginTop: 8, fontWeight: 700, color: isOnline(integrationHealth) ? '#1a7f37' : '#b42318' }}>
                {isOnline(integrationHealth) ? '🟢 Povezano' : '🔴 Nedostupno'}
              </div>
            </div>
          </div>
          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <Link to="/zzs/surveys" className="btn btn-secondary">Ankete</Link>
            <Link to="/zzs/imports" className="btn btn-secondary">Preuzimanje iz MUP-a</Link>
            <Link to="/zzs/reports" className="btn btn-secondary">Izveštaji</Link>
            <Link to="/zzs/analytics" className="btn btn-secondary">Analitika</Link>
          </div>
        </div>
      </div>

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

      <div>
        <button className="btn btn-secondary" onClick={load}>Osveži</button>
      </div>
    </div>
  )
}
