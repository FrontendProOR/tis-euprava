import { useEffect, useState } from 'react'
import {
  ZZSApi,
  type ViolationRecord,
  type CrimeRecord,
  type ResidenceRecord,
  type TrafficSafetyStat,
} from '../../api/zzs.api'
import '../../styles/dashboard.css'

const fmtDate = (v?: string) => (v ? new Date(v).toLocaleDateString('sr-RS') : '—')

export default function ZZSImportsPage() {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const [from, setFrom] = useState('2026-01-01')
  const [to, setTo] = useState('2026-12-31')

  const [violations, setViolations] = useState<ViolationRecord[]>([])
  const [crime, setCrime] = useState<CrimeRecord[]>([])
  const [residence, setResidence] = useState<ResidenceRecord[]>([])
  const [traffic, setTraffic] = useState<TrafficSafetyStat[]>([])

  const setStatus = (ok: string, err = '') => {
    setSuccess(ok)
    setError(err)
  }

  const refresh = async () => {
    const [v, c, r, t] = await Promise.allSettled([
      ZZSApi.listViolations(),
      ZZSApi.listCrime(),
      ZZSApi.listResidence(),
      ZZSApi.listTrafficSafety(),
    ])
    if (v.status === 'fulfilled') setViolations(Array.isArray(v.value.data) ? v.value.data : [])
    if (c.status === 'fulfilled') setCrime(Array.isArray(c.value.data) ? c.value.data : [])
    if (r.status === 'fulfilled') setResidence(Array.isArray(r.value.data) ? r.value.data : [])
    if (t.status === 'fulfilled') setTraffic(Array.isArray(t.value.data) ? t.value.data : [])
  }

  useEffect(() => {
    refresh()
  }, [])

  const run = async (fn: () => Promise<void>, okMsg: string, failMsg: string) => {
    setLoading(true)
    setStatus('', '')
    try {
      await fn()
      await refresh()
      setStatus(okMsg)
    } catch {
      setStatus('', failMsg)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📥 Preuzimanje podataka iz MUP-a</h1>
        <p>ZZS preko API-ja povlači agregirane podatke iz MUP servisa i priprema ih za analizu.</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="table-container">
        <div className="table-header"><h2>Preuzimanje po periodu</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group"><label className="form-label">Period od</label><input className="form-input" type="date" value={from} onChange={(e) => setFrom(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Period do</label><input className="form-input" type="date" value={to} onChange={(e) => setTo(e.target.value)} /></div>
          </div>
          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-primary" disabled={loading} onClick={() => run(() => ZZSApi.importViolations(from, to).then(() => undefined), 'Prekršaji preuzeti iz MUP-a.', 'Preuzimanje prekršaja nije uspelo.')}>Preuzmi prekršaje</button>
            <button className="btn btn-primary" disabled={loading} onClick={() => run(() => ZZSApi.importCrime(from, to).then(() => undefined), 'Kriminalitet preuzet iz MUP-a.', 'Preuzimanje kriminaliteta nije uspelo.')}>Preuzmi kriminalitet</button>
            <button className="btn btn-primary" disabled={loading} onClick={() => run(() => ZZSApi.importResidence().then(() => undefined), 'Prebivalište preuzeto iz MUP-a.', 'Preuzimanje prebivališta nije uspelo.')}>Preuzmi prebivalište</button>
            <button className="btn btn-secondary" disabled={loading} onClick={() => run(() => ZZSApi.generateTrafficSafety(from, to).then(() => undefined), 'Statistika bezbednosti saobraćaja generisana.', 'Generisanje statistike nije uspelo.')}>Generiši statistiku saobraćaja</button>
            <button className="btn btn-secondary" disabled={loading} onClick={refresh}>Osveži</button>
          </div>
        </div>
      </div>

      <div className="grid">
        <div className="stat-card"><div className="stat-icon">🚦</div><div className="value">{violations.reduce((s, v) => s + v.count, 0)}</div><div className="label">Prekršaji (ukupno)</div></div>
        <div className="stat-card accent-red"><div className="stat-icon">🚨</div><div className="value">{crime.reduce((s, c) => s + c.count, 0)}</div><div className="label">Krivična dela</div></div>
        <div className="stat-card accent-green"><div className="stat-icon">🏘</div><div className="value">{residence.reduce((s, r) => s + r.population, 0)}</div><div className="label">Stanovnici (uzorak)</div></div>
        <div className="stat-card"><div className="stat-icon">📊</div><div className="value">{traffic.length}</div><div className="label">Generisane statistike</div></div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Prekršaji (preuzeto iz MUP-a)</h2></div>
        <div className="table-wrapper">
          <table>
            <thead><tr><th>Tip prekršaja</th><th>Region</th><th>Opština</th><th>Broj</th><th>Datum</th></tr></thead>
            <tbody>
              {violations.length === 0 ? <tr><td colSpan={5}>Nema preuzetih prekršaja.</td></tr> : violations.map((v) => (
                <tr key={v.id}><td>{v.violationType}</td><td>{v.region}</td><td>{v.municipality || '—'}</td><td>{v.count}</td><td>{fmtDate(v.referenceDate)}</td></tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Kriminalitet (preuzeto iz MUP-a)</h2></div>
        <div className="table-wrapper">
          <table>
            <thead><tr><th>Tip krivičnog dela</th><th>Region</th><th>Opština</th><th>Broj</th><th>Datum</th></tr></thead>
            <tbody>
              {crime.length === 0 ? <tr><td colSpan={5}>Nema preuzetog kriminaliteta.</td></tr> : crime.map((c) => (
                <tr key={c.id}><td>{c.crimeType}</td><td>{c.region}</td><td>{c.municipality || '—'}</td><td>{c.count}</td><td>{fmtDate(c.referenceDate)}</td></tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Prebivalište (preuzeto iz MUP-a)</h2></div>
        <div className="table-wrapper">
          <table>
            <thead><tr><th>Region</th><th>Opština</th><th>Populacija</th><th>Datum</th></tr></thead>
            <tbody>
              {residence.length === 0 ? <tr><td colSpan={4}>Nema preuzetih podataka o prebivalištu.</td></tr> : residence.map((r) => (
                <tr key={r.id}><td>{r.region}</td><td>{r.municipality || '—'}</td><td>{r.population}</td><td>{fmtDate(r.referenceDate)}</td></tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Statistika bezbednosti u saobraćaju</h2></div>
        <div className="table-wrapper">
          <table>
            <thead><tr><th>Region</th><th>Ukupno prekršaja</th><th>Period od</th><th>Period do</th></tr></thead>
            <tbody>
              {traffic.length === 0 ? <tr><td colSpan={4}>Nema generisanih statistika.</td></tr> : traffic.map((t) => (
                <tr key={t.id}><td>{t.region}</td><td>{t.totalCount}</td><td>{fmtDate(t.periodFrom)}</td><td>{fmtDate(t.periodTo)}</td></tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
