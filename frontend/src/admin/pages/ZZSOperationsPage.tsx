import { useEffect, useMemo, useState } from 'react'
import { ZZSApi, type AnalyticsRun, type Report, type Survey } from '../../api/zzs.api'
import '../../styles/dashboard.css'

type OperationState = {
  loading: boolean
  error: string
  success: string
}

const DEFAULT_SURVEY_PAYLOAD = {
  title: 'Anketa o bezbednosti saobracaja',
  description: 'Pilot anketa za procenu percepcije bezbednosti.',
  questions: [
    { text: 'Koliko ste zadovoljni bezbednoscu u saobracaju?', type: 'SINGLE_CHOICE', required: true, orderIndex: 1, options: ['Nisko', 'Srednje', 'Visoko'] },
    { text: 'Koji je najveci problem u saobracaju u vasoj opstini?', type: 'TEXT', required: true, orderIndex: 2, options: [] },
  ],
}

const DEFAULT_SAMPLE_PAYLOAD = {
  targetPopulation: 'Punoletni gradjani Republike Srbije',
  sampleSize: 400,
  selectionMethod: 'Stratified random sampling',
  segments: [
    { name: 'Starost 18-35', description: 'Mladi gradjani', criteria: 'age BETWEEN 18 AND 35' },
    { name: 'Starost 36-65', description: 'Srednja starosna grupa', criteria: 'age BETWEEN 36 AND 65' },
  ],
  strata: [
    { name: 'Urbano', description: 'Gradovi', weight: 0.6 },
    { name: 'Ruralno', description: 'Sela', weight: 0.4 },
  ],
}

const DEFAULT_IMPORT_VIOLATIONS = [
  { violationType: 'BRZINA', region: 'Beograd', municipality: 'Novi Beograd', count: 23, referenceDate: '2026-04-01' },
]

const DEFAULT_IMPORT_CRIME = [
  { crimeType: 'KRADJA', region: 'Beograd', municipality: 'Zemun', count: 9, referenceDate: '2026-04-01' },
]

const DEFAULT_IMPORT_RESIDENCE = [
  { region: 'Beograd', municipality: 'Vozdovac', population: 157000, referenceDate: '2026-04-01' },
]

export default function ZZSOperationsPage() {
  const [surveys, setSurveys] = useState<Survey[]>([])
  const [selectedSurveyId, setSelectedSurveyId] = useState('')
  const [analyticsRuns, setAnalyticsRuns] = useState<AnalyticsRun[]>([])
  const [reports, setReports] = useState<Report[]>([])

  const [surveyPayloadText, setSurveyPayloadText] = useState(JSON.stringify(DEFAULT_SURVEY_PAYLOAD, null, 2))
  const [samplePayloadText, setSamplePayloadText] = useState(JSON.stringify(DEFAULT_SAMPLE_PAYLOAD, null, 2))
  const [emailRecipients, setEmailRecipients] = useState('analitika@zzs.rs,mup@uprava.rs')

  const [importViolationsText, setImportViolationsText] = useState(JSON.stringify(DEFAULT_IMPORT_VIOLATIONS, null, 2))
  const [importCrimeText, setImportCrimeText] = useState(JSON.stringify(DEFAULT_IMPORT_CRIME, null, 2))
  const [importResidenceText, setImportResidenceText] = useState(JSON.stringify(DEFAULT_IMPORT_RESIDENCE, null, 2))

  const [trafficFrom, setTrafficFrom] = useState('2026-04-01')
  const [trafficTo, setTrafficTo] = useState('2026-04-23')
  const [reportTitle, setReportTitle] = useState('Finalni izvestaj za MUP')
  const [reportType, setReportType] = useState('TRAFFIC_SAFETY')

  const [state, setState] = useState<OperationState>({ loading: false, error: '', success: '' })

  const selectedSurvey = useMemo(() => surveys.find((s) => s.id === selectedSurveyId) || null, [selectedSurveyId, surveys])

  const setBusy = (loading: boolean, success = '', error = '') => setState({ loading, success, error })

  const parseJsonText = <T,>(text: string): T => JSON.parse(text) as T

  const refresh = async () => {
    setBusy(true)
    try {
      const [surveyRes, runRes, reportRes] = await Promise.all([
        ZZSApi.listSurveys(),
        ZZSApi.listAnalyticsRuns(),
        ZZSApi.listReports(),
      ])

      const nextSurveys = Array.isArray(surveyRes.data) ? surveyRes.data : []
      setSurveys(nextSurveys)

      if (nextSurveys.length > 0 && !selectedSurveyId) {
        setSelectedSurveyId(nextSurveys[0].id)
      }

      setAnalyticsRuns(Array.isArray(runRes.data) ? runRes.data : [])
      setReports(Array.isArray(reportRes.data) ? reportRes.data : [])
      setBusy(false)
    } catch {
      setBusy(false, '', 'Nije moguce ucitati ZZS operacije. Proveri da li je korisnik ZZS analiticar.')
    }
  }

  useEffect(() => {
    refresh()
  }, [])

  const createSurvey = async () => {
    setBusy(true)
    try {
      const payload = parseJsonText<{ title: string; description: string; questions: Array<{ text: string; type: 'TEXT' | 'NUMBER' | 'SINGLE_CHOICE' | 'MULTI_CHOICE' | 'BOOLEAN'; required: boolean; orderIndex: number; options?: string[] }> }>(surveyPayloadText)
      await ZZSApi.createSurvey(payload)
      await refresh()
      setBusy(false, 'Anketa je kreirana i aktivirana.', '')
    } catch {
      setBusy(false, '', 'Neuspesno kreiranje ankete. Proveri JSON i privilegije.')
    }
  }

  const configureSample = async () => {
    if (!selectedSurveyId) {
      setBusy(false, '', 'Izaberi anketu.')
      return
    }

    setBusy(true)
    try {
      const payload = parseJsonText<{ targetPopulation: string; sampleSize: number; selectionMethod: string; segments: Array<{ name: string; description: string; criteria: string }>; strata: Array<{ name: string; description: string; weight: number }> }>(samplePayloadText)
      await ZZSApi.configureSample(selectedSurveyId, payload)
      setBusy(false, 'Uzorak je konfigurisan (segmentacija, stratifikacija, reprezentativnost).', '')
    } catch {
      setBusy(false, '', 'Neuspesna konfiguracija uzorka.')
    }
  }

  const sendSurveyEmail = async () => {
    if (!selectedSurveyId) {
      setBusy(false, '', 'Izaberi anketu.')
      return
    }

    setBusy(true)
    try {
      const recipients = emailRecipients.split(',').map((x) => x.trim()).filter(Boolean)
      await ZZSApi.sendSurveyByEmail(selectedSurveyId, {
        subject: 'Poziv za ucesce u anketi',
        body: 'Molimo vas da popunite anketu putem e-Uprava portala.',
        recipients,
      })
      setBusy(false, 'Kampanja slanja ankete je evidentirana.', '')
    } catch {
      setBusy(false, '', 'Slanje ankete nije uspelo.')
    }
  }

  const closeSurvey = async () => {
    if (!selectedSurveyId) {
      setBusy(false, '', 'Izaberi anketu.')
      return
    }

    setBusy(true)
    try {
      await ZZSApi.closeSurvey(selectedSurveyId)
      await refresh()
      setBusy(false, 'Anketa je zatvorena.', '')
    } catch {
      setBusy(false, '', 'Zatvaranje ankete nije uspelo.')
    }
  }

  const importData = async (kind: 'violations' | 'crime' | 'residence') => {
    setBusy(true)
    try {
      if (kind === 'violations') {
        const records = parseJsonText<Array<{ violationType: string; region: string; municipality: string; count: number; referenceDate: string }>>(importViolationsText)
        await ZZSApi.importViolations(records)
      }
      if (kind === 'crime') {
        const records = parseJsonText<Array<{ crimeType: string; region: string; municipality: string; count: number; referenceDate: string }>>(importCrimeText)
        await ZZSApi.importCrime(records)
      }
      if (kind === 'residence') {
        const records = parseJsonText<Array<{ region: string; municipality: string; population: number; referenceDate: string }>>(importResidenceText)
        await ZZSApi.importResidence(records)
      }
      setBusy(false, 'MUP podaci su preuzeti u ZZS servis.', '')
    } catch {
      setBusy(false, '', 'Uvoz podataka nije uspeo. Proveri JSON format.')
    }
  }

  const runAnalytics = async (kind: 'survey' | 'traffic' | 'crime' | 'residence') => {
    setBusy(true)
    try {
      if (kind === 'survey') {
        if (!selectedSurveyId) {
          setBusy(false, '', 'Izaberi anketu za analizu.')
          return
        }
        await ZZSApi.runSurveyAnalytics(selectedSurveyId)
      }
      if (kind === 'traffic') {
        await ZZSApi.runTrafficAnalytics(trafficFrom, trafficTo)
      }
      if (kind === 'crime') {
        await ZZSApi.runCrimeAnalytics()
      }
      if (kind === 'residence') {
        await ZZSApi.runResidenceAnalytics()
      }
      await refresh()
      setBusy(false, 'Analitika je uspesno izvrsena.', '')
    } catch {
      setBusy(false, '', 'Pokretanje analitike nije uspelo.')
    }
  }

  const createAndSendReport = async () => {
    setBusy(true)
    try {
      const sourceId = selectedSurveyId || 'traffic-safety'
      const report = await ZZSApi.createReport({ title: reportTitle, type: reportType, sourceId }).then((r) => r.data)
      await ZZSApi.sendReportToMup(report.id)
      await refresh()
      setBusy(false, 'Izvestaj je kreiran i oznacen kao poslat MUP-u.', '')
    } catch {
      setBusy(false, '', 'Kreiranje ili slanje izvestaja nije uspelo.')
    }
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>🧭 ZZS Operacije</h1>
        <p>Kompletan radni panel: ankete, uzorak, import iz MUP-a, analitika, dashboard i finalni izvestaj.</p>
      </div>

      {state.error && <div className="alert alert-error">{state.error}</div>}
      {state.success && <div className="alert alert-success">{state.success}</div>}

      <div className="table-container">
        <div className="table-header"><h2>1. Anketni tok (1.1, 1.2, 1.3, 1.4)</h2></div>
        <div className="page-form">
          <div className="form-group">
            <label className="form-label">JSON za kreiranje ankete</label>
            <textarea className="form-input" style={{ minHeight: 140 }} value={surveyPayloadText} onChange={(e) => setSurveyPayloadText(e.target.value)} />
          </div>
          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-primary" disabled={state.loading} onClick={createSurvey}>Kreiraj anketu</button>
            <button className="btn btn-secondary" disabled={state.loading} onClick={refresh}>Osvezi liste</button>
          </div>

          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Aktivna anketa</label>
              <select className="form-input" value={selectedSurveyId} onChange={(e) => setSelectedSurveyId(e.target.value)}>
                <option value="">Izaberi anketu</option>
                {surveys.map((s) => (<option key={s.id} value={s.id}>{s.title} · {s.status}</option>))}
              </select>
            </div>
            <div className="form-group">
              <label className="form-label">Primaoci mejla (zarez)</label>
              <input className="form-input" value={emailRecipients} onChange={(e) => setEmailRecipients(e.target.value)} />
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">JSON za uzorak</label>
            <textarea className="form-input" style={{ minHeight: 140 }} value={samplePayloadText} onChange={(e) => setSamplePayloadText(e.target.value)} />
          </div>

          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-secondary" disabled={state.loading || !selectedSurveyId} onClick={configureSample}>Sacuvaj uzorak</button>
            <button className="btn btn-secondary" disabled={state.loading || !selectedSurveyId} onClick={sendSurveyEmail}>Posalji anketu mejlom</button>
            <button className="btn btn-danger" disabled={state.loading || !selectedSurveyId} onClick={closeSurvey}>Zatvori anketu</button>
          </div>
          {selectedSurvey && <div className="empty-state-subtext">Izabrana anketa: {selectedSurvey.title} ({selectedSurvey.status})</div>}
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>2. MUP import i saobracajna statistika (1.6, 1.8, 1.9)</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group">
              <label className="form-label">JSON prekrsaja</label>
              <textarea className="form-input" style={{ minHeight: 120 }} value={importViolationsText} onChange={(e) => setImportViolationsText(e.target.value)} />
              <button className="btn btn-secondary" disabled={state.loading} onClick={() => importData('violations')}>Preuzmi prekrsaje iz MUP-a</button>
            </div>
            <div className="form-group">
              <label className="form-label">JSON kriminaliteta</label>
              <textarea className="form-input" style={{ minHeight: 120 }} value={importCrimeText} onChange={(e) => setImportCrimeText(e.target.value)} />
              <button className="btn btn-secondary" disabled={state.loading} onClick={() => importData('crime')}>Preuzmi kriminalitet iz MUP-a</button>
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">JSON prebivalista</label>
            <textarea className="form-input" style={{ minHeight: 120 }} value={importResidenceText} onChange={(e) => setImportResidenceText(e.target.value)} />
            <button className="btn btn-secondary" disabled={state.loading} onClick={() => importData('residence')}>Preuzmi prebivaliste iz MUP-a</button>
          </div>

          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Period od</label>
              <input className="form-input" type="date" value={trafficFrom} onChange={(e) => setTrafficFrom(e.target.value)} />
            </div>
            <div className="form-group">
              <label className="form-label">Period do</label>
              <input className="form-input" type="date" value={trafficTo} onChange={(e) => setTrafficTo(e.target.value)} />
            </div>
          </div>
          <button className="btn btn-primary" disabled={state.loading} onClick={() => runAnalytics('traffic')}>Generisi statistiku bezbednosti</button>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>3. Analitika i izvestavanje (1.5, 1.7)</h2></div>
        <div className="page-form">
          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-secondary" disabled={state.loading || !selectedSurveyId} onClick={() => runAnalytics('survey')}>Analiza ankete</button>
            <button className="btn btn-secondary" disabled={state.loading} onClick={() => runAnalytics('crime')}>Analiza kriminaliteta</button>
            <button className="btn btn-secondary" disabled={state.loading} onClick={() => runAnalytics('residence')}>Analiza prebivalista</button>
          </div>

          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Naslov finalnog izvestaja</label>
              <input className="form-input" value={reportTitle} onChange={(e) => setReportTitle(e.target.value)} />
            </div>
            <div className="form-group">
              <label className="form-label">Tip izvestaja</label>
              <select className="form-input" value={reportType} onChange={(e) => setReportType(e.target.value)}>
                <option value="SURVEY_ANALYSIS">SURVEY_ANALYSIS</option>
                <option value="TRAFFIC_SAFETY">TRAFFIC_SAFETY</option>
                <option value="CRIME_STATISTICS">CRIME_STATISTICS</option>
                <option value="RESIDENCE_STATISTICS">RESIDENCE_STATISTICS</option>
              </select>
            </div>
          </div>

          <button className="btn btn-primary" disabled={state.loading} onClick={createAndSendReport}>Kreiraj i posalji finalni izvestaj MUP-u</button>

          <div className="form-row">
            <div className="card" style={{ padding: 16 }}>
              <div className="section-label">Analytics run-ovi</div>
              <div style={{ marginTop: 8, fontWeight: 700 }}>{analyticsRuns.length}</div>
            </div>
            <div className="card" style={{ padding: 16 }}>
              <div className="section-label">Izvestaji</div>
              <div style={{ marginTop: 8, fontWeight: 700 }}>{reports.length}</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
