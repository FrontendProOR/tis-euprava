import { useContext, useEffect, useMemo, useState } from 'react'
import { AuthContext } from '../auth/context/AuthContext'
import { MUPApi } from '../api/mup.api'
import { VIOLATION_TYPES, CRIME_TYPES, KIND_LABEL, typesForKind, labelForOffenseType } from '../shared/utils/offenses'
import { formatCurrency } from '../shared/utils/requestWorkflow'
import '../styles/dashboard.css'

const fmtDate = (v?: string) => (v ? new Date(v).toLocaleDateString('sr-RS') : '—')
const today = () => new Date().toISOString().slice(0, 10)

export default function Offenses() {
  const auth = useContext(AuthContext)
  const isOfficer = auth?.user?.role === 'MUP_OFFICER'

  const [citizens, setCitizens] = useState<any[]>([])
  const [offenses, setOffenses] = useState<any[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const [agg, setAgg] = useState({ kind: 'VIOLATION', offenseType: VIOLATION_TYPES[0].value, region: 'Beograd', municipality: '', count: 10, referenceDate: today() })
  const [ind, setInd] = useState({ citizenId: '', kind: 'VIOLATION', offenseType: VIOLATION_TYPES[0].value, region: '', municipality: '', description: '', fineAmount: 5000, referenceDate: today() })

  const setStatus = (ok: string, err = '') => { setSuccess(ok); setError(err) }

  const refresh = async () => {
    try {
      const res = await MUPApi.listOffenses()
      setOffenses(Array.isArray(res.data) ? res.data : [])
    } catch {
      setOffenses([])
    }
  }

  useEffect(() => {
    if (!isOfficer) return
    const load = async () => {
      try {
        const res = await MUPApi.listCitizens()
        const list = Array.isArray(res.data) ? res.data : []
        setCitizens(list)
        if (list.length > 0) {
          const c = list[0]
          setInd((p) => ({ ...p, citizenId: c.id, region: c.address?.city ?? '', municipality: c.address?.municipality ?? '' }))
        }
      } catch {
        setCitizens([])
      }
      await refresh()
    }
    load()
  }, [isOfficer])

  const selectedCitizen = useMemo(() => citizens.find((c) => c.id === ind.citizenId), [citizens, ind.citizenId])

  const onIndCitizen = (id: string) => {
    const c = citizens.find((x) => x.id === id)
    setInd((p) => ({ ...p, citizenId: id, region: c?.address?.city ?? p.region, municipality: c?.address?.municipality ?? p.municipality }))
  }

  const changeKind = (which: 'agg' | 'ind', kind: string) => {
    const firstType = typesForKind(kind)[0].value
    if (which === 'agg') setAgg((p) => ({ ...p, kind, offenseType: firstType }))
    else setInd((p) => ({ ...p, kind, offenseType: firstType }))
  }

  const submitAggregate = async () => {
    setLoading(true); setStatus('', '')
    try {
      await MUPApi.addAggregateOffense({ ...agg, count: Number(agg.count) })
      await refresh()
      setStatus('Agregatni unos je sačuvan i uračunat u statistiku.')
    } catch (e: any) {
      setStatus('', e?.response?.data?.error || 'Unos nije uspeo.')
    } finally { setLoading(false) }
  }

  const submitIndividual = async () => {
    if (!ind.citizenId) { setStatus('', 'Izaberi građanina.'); return }
    setLoading(true); setStatus('', '')
    try {
      await MUPApi.addIndividualOffense({ ...ind, fineAmount: Number(ind.fineAmount) })
      await refresh()
      setStatus('Delo je evidentirano za građanina.')
    } catch (e: any) {
      setStatus('', e?.response?.data?.error || 'Unos nije uspeo.')
    } finally { setLoading(false) }
  }

  if (!isOfficer) {
    return (
      <div className="dashboard">
        <div className="dashboard-header"><h1>🚔 Prekršaji i krivična dela</h1></div>
        <div className="alert alert-error">Ova stranica je dostupna samo MUP službeniku.</div>
      </div>
    )
  }

  const citizenName = (c: any) => `${c.first_name ?? c.firstName ?? ''} ${c.last_name ?? c.lastName ?? ''}`.trim() || c.jmbg || c.id

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>🚔 Prekršaji i krivična dela</h1>
        <p>Ručni unos podataka i evidentiranje dela po građaninu. Svaki unos ažurira statistiku.</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="table-container">
        <div className="table-header"><h2>Agregatni unos (po opštini / regionu)</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Vrsta</label>
              <select className="form-input" value={agg.kind} onChange={(e) => changeKind('agg', e.target.value)}>
                <option value="VIOLATION">Prekršaj</option>
                <option value="CRIME">Krivično delo</option>
              </select>
            </div>
            <div className="form-group">
              <label className="form-label">Tip</label>
              <select className="form-input" value={agg.offenseType} onChange={(e) => setAgg((p) => ({ ...p, offenseType: e.target.value }))}>
                {typesForKind(agg.kind).map((t) => <option key={t.value} value={t.value}>{t.label}</option>)}
              </select>
            </div>
          </div>
          <div className="form-row">
            <div className="form-group"><label className="form-label">Region</label><input className="form-input" value={agg.region} onChange={(e) => setAgg((p) => ({ ...p, region: e.target.value }))} /></div>
            <div className="form-group"><label className="form-label">Opština</label><input className="form-input" value={agg.municipality} onChange={(e) => setAgg((p) => ({ ...p, municipality: e.target.value }))} /></div>
          </div>
          <div className="form-row">
            <div className="form-group"><label className="form-label">Broj</label><input className="form-input" type="number" min={1} value={agg.count} onChange={(e) => setAgg((p) => ({ ...p, count: Number(e.target.value) || 0 }))} /></div>
            <div className="form-group"><label className="form-label">Datum</label><input className="form-input" type="date" value={agg.referenceDate} onChange={(e) => setAgg((p) => ({ ...p, referenceDate: e.target.value }))} /></div>
          </div>
          <div><button className="btn btn-primary" disabled={loading} onClick={submitAggregate}>Sačuvaj agregatni unos</button></div>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Unos dela za građanina</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Građanin</label>
              <select className="form-input" value={ind.citizenId} onChange={(e) => onIndCitizen(e.target.value)}>
                <option value="">— Izaberi građanina —</option>
                {citizens.map((c) => <option key={c.id} value={c.id}>{citizenName(c)}{c.jmbg ? ` (${c.jmbg})` : ''}</option>)}
              </select>
            </div>
            <div className="form-group">
              <label className="form-label">Vrsta</label>
              <select className="form-input" value={ind.kind} onChange={(e) => changeKind('ind', e.target.value)}>
                <option value="VIOLATION">Prekršaj</option>
                <option value="CRIME">Krivično delo</option>
              </select>
            </div>
          </div>
          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Tip</label>
              <select className="form-input" value={ind.offenseType} onChange={(e) => setInd((p) => ({ ...p, offenseType: e.target.value }))}>
                {typesForKind(ind.kind).map((t) => <option key={t.value} value={t.value}>{t.label}</option>)}
              </select>
            </div>
            <div className="form-group"><label className="form-label">Iznos kazne (RSD)</label><input className="form-input" type="number" min={0} value={ind.fineAmount} onChange={(e) => setInd((p) => ({ ...p, fineAmount: Number(e.target.value) || 0 }))} /></div>
          </div>
          <div className="form-row">
            <div className="form-group"><label className="form-label">Region</label><input className="form-input" value={ind.region} onChange={(e) => setInd((p) => ({ ...p, region: e.target.value }))} /></div>
            <div className="form-group"><label className="form-label">Opština</label><input className="form-input" value={ind.municipality} onChange={(e) => setInd((p) => ({ ...p, municipality: e.target.value }))} /></div>
          </div>
          <div className="form-group"><label className="form-label">Opis</label><input className="form-input" value={ind.description} onChange={(e) => setInd((p) => ({ ...p, description: e.target.value }))} placeholder="Kratak opis dela" /></div>
          <div className="form-row">
            <div className="form-group"><label className="form-label">Datum</label><input className="form-input" type="date" value={ind.referenceDate} onChange={(e) => setInd((p) => ({ ...p, referenceDate: e.target.value }))} /></div>
          </div>
          {selectedCitizen && <div className="empty-state-subtext">Delo se evidentira za: <strong>{citizenName(selectedCitizen)}</strong></div>}
          <div><button className="btn btn-primary" disabled={loading} onClick={submitIndividual}>Evidentiraj delo</button></div>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <h2>Evidentirana dela ({offenses.length})</h2>
          <button className="btn btn-secondary btn-sm" onClick={refresh}>Osveži</button>
        </div>
        <div className="table-wrapper">
          <table>
            <thead><tr><th>Građanin</th><th>Vrsta</th><th>Tip</th><th>Region/Opština</th><th>Iznos</th><th>Status</th><th>Datum</th></tr></thead>
            <tbody>
              {offenses.length === 0 ? <tr><td colSpan={7}>Nema evidentiranih dela.</td></tr> : offenses.map((o) => (
                <tr key={o.id}>
                  <td>{`${o.firstName ?? ''} ${o.lastName ?? ''}`.trim() || o.citizenId?.slice(0, 8)}</td>
                  <td>{KIND_LABEL[o.kind] ?? o.kind}</td>
                  <td>{labelForOffenseType(o.offenseType)}</td>
                  <td>{o.region}{o.municipality ? ` / ${o.municipality}` : ''}</td>
                  <td>{formatCurrency(o.fineAmount)}</td>
                  <td>{o.status === 'PAID' ? '✅ Plaćeno' : '⏳ Neplaćeno'}</td>
                  <td>{fmtDate(o.referenceDate)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  )
}
