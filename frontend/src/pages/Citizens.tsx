import React, { useContext, useEffect, useState } from 'react'
import { AuthContext } from '../auth/context/AuthContext'
import { MUPApi } from '../api/mup.api'
import '../styles/dashboard.css'

export default function Citizens() {
  const auth = useContext(AuthContext)
  const isCitizen = auth?.user?.role === 'CITIZEN'

  const [citizens, setCitizens] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const loadCitizens = async () => {
    setLoading(true)
    setError('')
    try {
      const res = await MUPApi.listCitizens()
      setCitizens(Array.isArray(res.data) ? res.data : [])
    } catch {
      setError('Greška pri učitavanju građana')
      setCitizens([])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    if (!isCitizen) {
      loadCitizens()
    }
  }, [isCitizen])

  if (isCitizen) {
    return (
      <div className="dashboard">
        <div className="dashboard-header">
          <h1>👥 Građani</h1>
          <p>Ova sekcija je dostupna samo službenicima</p>
        </div>
        <div className="alert alert-warning">Nemate ovlašćenje za pregled liste građana.</div>
      </div>
    )
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>👥 Građani</h1>
        <p>Pregled registrovanih građana u sistemu</p>
      </div>

      <div className="table-container">
        <div className="table-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h2>Registrovani građani ({citizens.length})</h2>
          <button className="btn btn-secondary btn-sm" onClick={loadCitizens}>Osveži</button>
        </div>

        {error && <div className="alert alert-error" style={{ margin: '12px 20px' }}>{error}</div>}

        {loading ? (
          <div className="loading">Učitavanje građana...</div>
        ) : citizens.length === 0 ? (
          <div className="empty-state">
            <div className="empty-state-icon">👥</div>
            <div className="empty-state-text">Nema registrovanih građana</div>
          </div>
        ) : (
          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>Ime i prezime</th>
                  <th>JMBG</th>
                  <th>Datum rođenja</th>
                  <th>Email</th>
                  <th>Telefon</th>
                  <th>Adresa</th>
                </tr>
              </thead>
              <tbody>
                {citizens.map((c) => (
                  <tr key={c.id}>
                    <td><strong>{c.first_name} {c.last_name}</strong></td>
                    <td>{c.jmbg || '-'}</td>
                    <td>{c.date_of_birth ? new Date(c.date_of_birth).toLocaleDateString('sr-RS') : '-'}</td>
                    <td>{c.email || '-'}</td>
                    <td>{c.phone_number || '-'}</td>
                    <td>{[c.address?.street, c.address?.number, c.address?.city].filter(Boolean).join(' ') || '-'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}
