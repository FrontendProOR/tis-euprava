import { useContext, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { AuthContext } from '../auth/context/AuthContext'
import { MUPApi } from '../api/mup.api'
import { ZZSApi } from '../api/zzs.api'
import '../styles/dashboard.css'

interface Stats {
  citizens: number
  requests: number
  appointments: number
  payments: number
  certificates: number
}

export default function Dashboard() {
  const auth = useContext(AuthContext)
  const isCitizen = auth?.user?.role === 'CITIZEN'
  const [stats, setStats] = useState<Stats>({ citizens: 0, requests: 0, appointments: 0, payments: 0, certificates: 0 })
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const load = async () => {
      setLoading(true)
      try {
        if (auth?.service === 'MUP') {
          const [citizens, requests, appointments, payments, certificates] = await Promise.all([
            !isCitizen ? MUPApi.listCitizens().then(r => Array.isArray(r.data) ? r.data.length : 0).catch(() => 0) : Promise.resolve(0),
            MUPApi.listRequests().then(r => Array.isArray(r.data) ? r.data.length : 0).catch(() => 0),
            MUPApi.listAppointments().then(r => Array.isArray(r.data) ? r.data.length : 0).catch(() => 0),
            MUPApi.listPayments().then(r => Array.isArray(r.data) ? r.data.length : 0).catch(() => 0),
            MUPApi.listCertificates().then(r => Array.isArray(r.data) ? r.data.length : 0).catch(() => 0),
          ])
          setStats({ citizens, requests, appointments, payments, certificates })
          return
        }

        if (auth?.service === 'ZZS') {
          const overview = await ZZSApi.getOverview().then(r => r.data)
          setStats({
            citizens: Number(overview?.citizens || 0),
            requests: Number(overview?.requests || 0),
            appointments: Number(overview?.appointments || 0),
            payments: Number(overview?.payments || 0),
            certificates: Number(overview?.certificates || 0),
          })
        }
      } finally {
        setLoading(false)
      }
    }
    load()
  }, [auth?.service, isCitizen])

  if (loading) {
    return (
      <div className="dashboard">
        <div className="loading">Učitavanje pregleda...</div>
      </div>
    )
  }

  const userName = auth?.user?.firstName
    ? `${auth.user.firstName} ${auth.user.lastName}`
    : auth?.user?.username ?? ''

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>🏠 Pregled</h1>
        <p>
          Dobrodošli, <strong>{userName}</strong>!
          {' '}Koristite navigaciju s leve strane za pristup servisima.
        </p>
      </div>

      {/* Stats grid */}
      <div className="grid">
        {!isCitizen && (
          <div className="stat-card">
            <div className="stat-icon">👥</div>
            <div className="value">{stats.citizens}</div>
            <div className="label">Registrovani Građani</div>
          </div>
        )}
        <div className="stat-card">
          <div className="stat-icon">📋</div>
          <div className="value">{stats.requests}</div>
          <div className="label">{isCitizen ? 'Moji Zahtevi' : 'Ukupno Zahteva'}</div>
        </div>
        <div className="stat-card accent-orange">
          <div className="stat-icon">📅</div>
          <div className="value">{stats.appointments}</div>
          <div className="label">{isCitizen ? 'Moji Termini' : 'Zakazani Termini'}</div>
        </div>
        <div className="stat-card accent-green">
          <div className="stat-icon">💳</div>
          <div className="value">{stats.payments}</div>
          <div className="label">{isCitizen ? 'Moja Plaćanja' : 'Ukupno Plaćanja'}</div>
        </div>
        <div className="stat-card">
          <div className="stat-icon">📜</div>
          <div className="value">{stats.certificates}</div>
          <div className="label">{isCitizen ? 'Moji Sertifikati' : 'Izdati Sertifikati'}</div>
        </div>
      </div>

      {/* Quick links */}
      <div className="table-container">
        <div className="table-header">
          <h2>Brzi Pristup</h2>
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(180px, 1fr))', gap: '12px', padding: '16px 20px' }}>
          <Link to="/requests" style={{ textDecoration: 'none' }}>
            <div className="stat-card" style={{ cursor: 'pointer', textAlign: 'center' }}>
              <div className="stat-icon">📋</div>
              <div className="label">Zahtevi</div>
            </div>
          </Link>
          <Link to="/appointments" style={{ textDecoration: 'none' }}>
            <div className="stat-card" style={{ cursor: 'pointer', textAlign: 'center' }}>
              <div className="stat-icon">📅</div>
              <div className="label">Termini</div>
            </div>
          </Link>
          <Link to="/payments" style={{ textDecoration: 'none' }}>
            <div className="stat-card" style={{ cursor: 'pointer', textAlign: 'center' }}>
              <div className="stat-icon">💳</div>
              <div className="label">Plaćanja</div>
            </div>
          </Link>
          <Link to="/certificates" style={{ textDecoration: 'none' }}>
            <div className="stat-card" style={{ cursor: 'pointer', textAlign: 'center' }}>
              <div className="stat-icon">📜</div>
              <div className="label">Sertifikati</div>
            </div>
          </Link>
          {!isCitizen && (
            <Link to="/citizens" style={{ textDecoration: 'none' }}>
              <div className="stat-card" style={{ cursor: 'pointer', textAlign: 'center' }}>
                <div className="stat-icon">👥</div>
                <div className="label">Građani</div>
              </div>
            </Link>
          )}
        </div>
      </div>
    </div>
  )
}
