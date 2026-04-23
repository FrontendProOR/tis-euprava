import { useState } from 'react'
import { ZZSApi } from '../../api/zzs.api'
import '../../styles/dashboard.css'

export default function ZZSImportsPage() {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const [violationType, setViolationType] = useState('BRZINA')
  const [violationRegion, setViolationRegion] = useState('Beograd')
  const [violationMunicipality, setViolationMunicipality] = useState('Novi Beograd')
  const [violationCount, setViolationCount] = useState(10)
  const [violationDate, setViolationDate] = useState('2026-04-20')

  const [crimeType, setCrimeType] = useState('KRADJA')
  const [crimeRegion, setCrimeRegion] = useState('Beograd')
  const [crimeMunicipality, setCrimeMunicipality] = useState('Zemun')
  const [crimeCount, setCrimeCount] = useState(5)
  const [crimeDate, setCrimeDate] = useState('2026-04-20')

  const [resRegion, setResRegion] = useState('Beograd')
  const [resMunicipality, setResMunicipality] = useState('Vozdovac')
  const [resPopulation, setResPopulation] = useState(150000)
  const [resDate, setResDate] = useState('2026-04-20')

  const [trafficFrom, setTrafficFrom] = useState('2026-04-01')
  const [trafficTo, setTrafficTo] = useState('2026-04-23')

  const setStatus = (ok: string, err = '') => {
    setSuccess(ok)
    setError(err)
  }

  const run = async (fn: () => Promise<void>, okMsg: string, failMsg: string) => {
    setLoading(true)
    setStatus('', '')
    try {
      await fn()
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
        <h1>📥 Uvoz Podataka iz MUP-a</h1>
        <p>Stavke 1.6, 1.6.1, 1.6.2, 1.8 i 1.9 iz dijagrama.</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="table-container">
        <div className="table-header"><h2>Prekršaji iz MUP-a</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group"><label className="form-label">Tip prekršaja</label><input className="form-input" value={violationType} onChange={(e) => setViolationType(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Region</label><input className="form-input" value={violationRegion} onChange={(e) => setViolationRegion(e.target.value)} /></div>
          </div>
          <div className="form-row">
            <div className="form-group"><label className="form-label">Opština</label><input className="form-input" value={violationMunicipality} onChange={(e) => setViolationMunicipality(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Broj</label><input className="form-input" type="number" value={violationCount} onChange={(e) => setViolationCount(Number(e.target.value) || 0)} /></div>
          </div>
          <div className="form-group"><label className="form-label">Datum</label><input className="form-input" type="date" value={violationDate} onChange={(e) => setViolationDate(e.target.value)} /></div>
          <button className="btn btn-secondary" disabled={loading} onClick={() => run(() => ZZSApi.importViolations([{ violationType, region: violationRegion, municipality: violationMunicipality, count: violationCount, referenceDate: violationDate }]).then(() => undefined), 'Prekršaji uspešno preuzeti.', 'Uvoz prekršaja nije uspeo.')}>Preuzmi prekršaje</button>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Kriminalitet iz MUP-a</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group"><label className="form-label">Tip krivičnog dela</label><input className="form-input" value={crimeType} onChange={(e) => setCrimeType(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Region</label><input className="form-input" value={crimeRegion} onChange={(e) => setCrimeRegion(e.target.value)} /></div>
          </div>
          <div className="form-row">
            <div className="form-group"><label className="form-label">Opština</label><input className="form-input" value={crimeMunicipality} onChange={(e) => setCrimeMunicipality(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Broj</label><input className="form-input" type="number" value={crimeCount} onChange={(e) => setCrimeCount(Number(e.target.value) || 0)} /></div>
          </div>
          <div className="form-group"><label className="form-label">Datum</label><input className="form-input" type="date" value={crimeDate} onChange={(e) => setCrimeDate(e.target.value)} /></div>
          <button className="btn btn-secondary" disabled={loading} onClick={() => run(() => ZZSApi.importCrime([{ crimeType, region: crimeRegion, municipality: crimeMunicipality, count: crimeCount, referenceDate: crimeDate }]).then(() => undefined), 'Kriminalitet uspešno preuzet.', 'Uvoz kriminaliteta nije uspeo.')}>Preuzmi kriminalitet</button>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Prebivalište iz MUP-a</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group"><label className="form-label">Region</label><input className="form-input" value={resRegion} onChange={(e) => setResRegion(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Opština</label><input className="form-input" value={resMunicipality} onChange={(e) => setResMunicipality(e.target.value)} /></div>
          </div>
          <div className="form-row">
            <div className="form-group"><label className="form-label">Populacija</label><input className="form-input" type="number" value={resPopulation} onChange={(e) => setResPopulation(Number(e.target.value) || 0)} /></div>
            <div className="form-group"><label className="form-label">Datum</label><input className="form-input" type="date" value={resDate} onChange={(e) => setResDate(e.target.value)} /></div>
          </div>
          <button className="btn btn-secondary" disabled={loading} onClick={() => run(() => ZZSApi.importResidence([{ region: resRegion, municipality: resMunicipality, population: resPopulation, referenceDate: resDate }]).then(() => undefined), 'Prebivalište uspešno preuzeto.', 'Uvoz prebivališta nije uspeo.')}>Preuzmi prebivalište</button>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Statistika bezbednosti saobraćaja</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group"><label className="form-label">Period od</label><input className="form-input" type="date" value={trafficFrom} onChange={(e) => setTrafficFrom(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Period do</label><input className="form-input" type="date" value={trafficTo} onChange={(e) => setTrafficTo(e.target.value)} /></div>
          </div>
          <button className="btn btn-primary" disabled={loading} onClick={() => run(() => ZZSApi.generateTrafficSafety(trafficFrom, trafficTo).then(() => undefined), 'Statistika bezbednosti je generisana.', 'Generisanje statistike nije uspelo.')}>Generiši statistiku</button>
        </div>
      </div>
    </div>
  )
}
