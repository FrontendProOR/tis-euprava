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

const FEATURE_CARDS = [
  { code: '1.1', title: 'Kreiranje anketa', text: 'Definisanje i objava statističkih anketa.' },
  { code: '1.2', title: 'Upravljanje uzorkom', text: 'Segmentacija, stratifikacija i kontrola reprezentativnosti.' },
  { code: '1.3', title: 'Slanje ankete', text: 'Distribucija anketa putem mejla.' },
  { code: '1.4', title: 'Zatvaranje ankete', text: 'Zaključavanje unosa i priprema za obradu.' },
  { code: '1.5', title: 'Analiza podataka', text: 'Agregacija, izveštaji i dashboard prikaz.' },
  { code: '1.6', title: 'Statistika bezbednosti u saobraćaju', text: 'Preuzimanje i agregacija podataka iz MUP-a.' },
  { code: '1.7', title: 'Finalni izveštaj', text: 'Slanje finalnog izveštaja MUP-u.' },
  { code: '1.8', title: 'Kriminalitet', text: 'Preuzimanje kriminaliteta iz MUP-a.' },
  { code: '1.9', title: 'Prebivalište', text: 'Preuzimanje podataka o prebivalištu.' },
  { code: '3.1', title: 'Popunjavanje ankete', text: 'Unos odgovora kroz servisni front.' },
]

const formatHealth = (health?: ZZSHealth | null) => {
  if (!health) return 'nije dostupno'
  return `${health.status}${health.service ? ` · ${health.service}` : ''}`
}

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
      { title: 'Odobreni', value: `${overview.requests ? Math.round((overview.approvedRequests / overview.requests) * 100) : 0}%`, hint: 'Stopa odobrenja', tone: 'green' },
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

      if (overviewRes.status === 'fulfilled') setOverview(overviewRes.value.data)
      else setOverview(null)

      if (byTypeRes.status === 'fulfilled' && Array.isArray(byTypeRes.value.data)) {
        setByType(byTypeRes.value.data)
      } else {
        setByType([])
      }

      if (healthRes.status === 'fulfilled') setServiceHealth(healthRes.value.data)
      else setServiceHealth(null)

      if (integrationRes.status === 'fulfilled') setIntegrationHealth(integrationRes.value.data)
      else setIntegrationHealth(null)

      if (overviewRes.status === 'rejected' && byTypeRes.status === 'rejected') {
        setError('ZZS servis je dostupan, ali analitički podaci nisu učitani.')
      } else if (healthRes.status === 'rejected' || integrationRes.status === 'rejected') {
        setError('Analitika je učitana, ali status komunikacije nije u potpunosti dostupan.')
      }
    } catch {
      setError('Greška pri učitavanju ZZS servisa')
      setOverview(null)
      setByType([])
      setServiceHealth(null)
      setIntegrationHealth(null)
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
        <h1>📊 ZZS Servis</h1>
        <p>Pregled anketa, analitike i međuservisne komunikacije sa MUP-om.</p>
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
        <div className="table-header">
          <h2>Komunikacija servisa</h2>
        </div>
        <div className="page-form" style={{ gap: 12 }}>
          <div className="form-row">
            <div className="card" style={{ padding: 16 }}>
              <div className="section-label">ZZS API</div>
              <div style={{ marginTop: 8, fontWeight: 700 }}>{formatHealth(serviceHealth)}</div>
              <div className="empty-state-subtext" style={{ marginTop: 6 }}>Osnovni zdravstveni endpoint servisa.</div>
            </div>
            <div className="card" style={{ padding: 16 }}>
              <div className="section-label">MUP integracija</div>
              <div style={{ marginTop: 8, fontWeight: 700 }}>{formatHealth(integrationHealth)}</div>
              <div className="empty-state-subtext" style={{ marginTop: 6 }}>Prijem događaja iz MUP-a preko `/api/integration/mup-events`.</div>
            </div>
          </div>
          <div className="empty-state-subtext">
            ZZS čita agregirane podatke i prima događaje o zahtevima, plaćanjima i statusima iz MUP servisa.
          </div>
          <div>
            <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
              <Link to="/zzs/surveys" className="btn btn-secondary">Ankete</Link>
              <Link to="/zzs/imports" className="btn btn-secondary">MUP uvoz</Link>
              <Link to="/zzs/reports" className="btn btn-secondary">Izveštaji</Link>
              <Link to="/zzs/analytics" className="btn btn-secondary">Otvori analitiku</Link>
              <Link to="/zzs/survey-respond" className="btn btn-secondary">Popuni anketu</Link>
            </div>
          </div>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header">
          <h2>Funkcionalnosti ZZS servisa</h2>
        </div>
        <div style={{ padding: '18px 20px', display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: 12 }}>
          {FEATURE_CARDS.map((item) => (
            <div key={item.code} className="stat-card">
              <div className="section-label">{item.code}</div>
              <div style={{ marginTop: 8, fontWeight: 700 }}>{item.title}</div>
              <div className="empty-state-subtext" style={{ marginTop: 6 }}>{item.text}</div>
            </div>
          ))}
        </div>
      </div>

      <div className="table-container">
        <div className="table-header">
          <h2>Zahtevi po tipu dokumenta</h2>
        </div>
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
        <button className="btn btn-secondary" onClick={load}>Osveži ZZS servis</button>
      </div>
    </div>
  )
}