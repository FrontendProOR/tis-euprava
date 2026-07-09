import { useEffect, useMemo, useState } from 'react'
import {
  ZZSApi,
  type Survey,
  type SurveyQuestion,
  type QuestionType,
  type SampleSegment,
  type SampleStratum,
  type SurveyResponse,
  type AggregationResult,
} from '../../api/zzs.api'
import '../../styles/dashboard.css'

type RepCheck = { metricName: string; expectedValue: number; actualValue: number; passed: boolean }

type QuestionDraft = {
  text: string
  type: QuestionType
  required: boolean
  options: string[]
  minValue: string
  maxValue: string
}

type SegmentDraft = { name: string; description: string; criteria: string }
type StratumDraft = { name: string; description: string; weight: string }

const MAX_QUESTIONS = 10
const SURVEY_PAGE_SIZE = 5
const RESPONSES_LIMIT = 5

const SELECTION_METHODS = [
  'Prost slučajni uzorak',
  'Stratifikovani slučajni uzorak',
  'Sistematski uzorak',
  'Klaster (grupni) uzorak',
  'Kvotni uzorak',
]

const TYPE_LABELS: Record<QuestionType, string> = {
  SINGLE_CHOICE: 'Jedan izbor',
  MULTI_CHOICE: 'Više izbora',
  BOOLEAN: 'DA / NE',
  NUMBER: 'Broj (raspon)',
  TEXT: 'Tekst',
}

const isChoice = (t: QuestionType) => t === 'SINGLE_CHOICE' || t === 'MULTI_CHOICE'
const emptyQuestion = (): QuestionDraft => ({ text: '', type: 'SINGLE_CHOICE', required: true, options: ['', ''], minValue: '', maxValue: '' })
const defaultSegments = (): SegmentDraft[] => [
  { name: 'Mladi (18–35)', description: 'Mlađa populacija', criteria: 'age BETWEEN 18 AND 35' },
  { name: 'Srednji (36–65)', description: 'Srednja starosna grupa', criteria: 'age BETWEEN 36 AND 65' },
]
const defaultStrata = (): StratumDraft[] => [
  { name: 'Urbano', description: 'Gradska područja', weight: '0.6' },
  { name: 'Ruralno', description: 'Seoska područja', weight: '0.4' },
]

const fmtDateTime = (v?: string) => (v ? new Date(v).toLocaleString('sr-RS') : '—')

const statusBadge = (status: string) => {
  const tone = status === 'ACTIVE' ? 'green' : status === 'CLOSED' ? 'red' : 'orange'
  return <span className={`progress-bar-fill ${tone}`} style={{ display: 'inline-block', padding: '2px 10px', borderRadius: 12, color: '#fff', fontSize: 12, fontWeight: 700 }}>{status}</span>
}

const renderMetricValue = (value: string) => {
  try {
    const parsed = JSON.parse(value)
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      const entries = Object.entries(parsed as Record<string, number>)
      if (entries.length === 0) return <span className="empty-state-subtext">nema odgovora</span>
      return (
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
          {entries.map(([k, v]) => (
            <span key={k} style={{ padding: '2px 10px', background: 'rgba(0,0,0,0.06)', borderRadius: 12, fontSize: 13 }}>
              <strong>{k}</strong>: {v}
            </span>
          ))}
        </div>
      )
    }
  } catch {
    /* plain value */
  }
  return <span>{value}</span>
}

export default function ZZSSurveysPage() {
  const [surveys, setSurveys] = useState<Survey[]>([])
  const [selectedSurveyId, setSelectedSurveyId] = useState('')
  const [surveyPage, setSurveyPage] = useState(0)

  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [questions, setQuestions] = useState<QuestionDraft[]>([emptyQuestion()])
  const [recipients, setRecipients] = useState('analitika@zzs.rs,mup@uprava.rs')

  const [targetPopulation, setTargetPopulation] = useState('Punoletni gradjani Republike Srbije')
  const [sampleSize, setSampleSize] = useState(400)
  const [selectionMethod, setSelectionMethod] = useState(SELECTION_METHODS[1])
  const [segmentsDraft, setSegmentsDraft] = useState<SegmentDraft[]>(defaultSegments())
  const [strataDraft, setStrataDraft] = useState<StratumDraft[]>(defaultStrata())

  // Loaded representativeness / responses / analytics for the selected survey
  const [checks, setChecks] = useState<RepCheck[]>([])
  const [responses, setResponses] = useState<SurveyResponse[]>([])
  const [aggregations, setAggregations] = useState<AggregationResult[]>([])

  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const setStatus = (ok: string, err = '') => {
    setSuccess(ok)
    setError(err)
  }

  // ---- Question builder helpers ----
  const updateQuestion = (i: number, patch: Partial<QuestionDraft>) =>
    setQuestions((qs) => qs.map((q, idx) => (idx === i ? { ...q, ...patch } : q)))
  const changeType = (i: number, type: QuestionType) =>
    setQuestions((qs) => qs.map((q, idx) => {
      if (idx !== i) return q
      const next: QuestionDraft = { ...q, type }
      if (isChoice(type) && next.options.length < 2) next.options = ['', '']
      return next
    }))
  const addQuestion = () => setQuestions((qs) => (qs.length >= MAX_QUESTIONS ? qs : [...qs, emptyQuestion()]))
  const removeQuestion = (i: number) => setQuestions((qs) => (qs.length <= 1 ? qs : qs.filter((_, idx) => idx !== i)))
  const addOption = (i: number) => setQuestions((qs) => qs.map((q, idx) => (idx === i ? { ...q, options: [...q.options, ''] } : q)))
  const removeOption = (qi: number, oi: number) =>
    setQuestions((qs) => qs.map((q, idx) => (idx === qi ? { ...q, options: q.options.length <= 2 ? q.options : q.options.filter((_, k) => k !== oi) } : q)))
  const updateOption = (qi: number, oi: number, value: string) =>
    setQuestions((qs) => qs.map((q, idx) => (idx === qi ? { ...q, options: q.options.map((o, k) => (k === oi ? value : o)) } : q)))

  // ---- Sample config helpers ----
  const addSegment = () => setSegmentsDraft((d) => [...d, { name: '', description: '', criteria: '' }])
  const removeSegment = (i: number) => setSegmentsDraft((d) => (d.length <= 1 ? d : d.filter((_, k) => k !== i)))
  const updateSegment = (i: number, patch: Partial<SegmentDraft>) => setSegmentsDraft((d) => d.map((s, k) => (k === i ? { ...s, ...patch } : s)))
  const addStratum = () => setStrataDraft((d) => [...d, { name: '', description: '', weight: '0' }])
  const removeStratum = (i: number) => setStrataDraft((d) => (d.length <= 1 ? d : d.filter((_, k) => k !== i)))
  const updateStratum = (i: number, patch: Partial<StratumDraft>) => setStrataDraft((d) => d.map((s, k) => (k === i ? { ...s, ...patch } : s)))

  const weightSum = useMemo(() => strataDraft.reduce((s, x) => s + (Number(x.weight) || 0), 0), [strataDraft])
  const allocation = useMemo(() => strataDraft.map((s) => ({ name: s.name || '—', weight: Number(s.weight) || 0, count: Math.round(sampleSize * (Number(s.weight) || 0)) })), [strataDraft, sampleSize])

  const totalPages = Math.max(1, Math.ceil(surveys.length / SURVEY_PAGE_SIZE))
  const page = Math.min(surveyPage, totalPages - 1)
  const pagedSurveys = surveys.slice(page * SURVEY_PAGE_SIZE, page * SURVEY_PAGE_SIZE + SURVEY_PAGE_SIZE)

  const refresh = async () => {
    setLoading(true)
    setError('')
    try {
      const data = await ZZSApi.listSurveys().then((r) => (Array.isArray(r.data) ? r.data : []))
      setSurveys(data)
      if (!selectedSurveyId && data.length > 0) {
        setSelectedSurveyId(data[0].id)
      }
    } catch {
      setError('Nije moguce ucitati ankete.')
    } finally {
      setLoading(false)
    }
  }

  const loadDetails = async (surveyId: string) => {
    if (!surveyId) {
      setChecks([]); setResponses([]); setAggregations([])
      return
    }
    const [sampleRes, respRes] = await Promise.allSettled([
      ZZSApi.getSample(surveyId),
      ZZSApi.listSurveyResponses(surveyId),
    ])
    if (sampleRes.status === 'fulfilled') {
      const data = sampleRes.value.data
      setChecks(Array.isArray(data?.checks) ? (data.checks as RepCheck[]) : [])
      if (data?.sample) {
        setTargetPopulation(data.sample.targetPopulation)
        setSampleSize(data.sample.sampleSize)
        setSelectionMethod(data.sample.selectionMethod)
      }
      if (Array.isArray(data?.segments) && data.segments.length > 0) {
        setSegmentsDraft(data.segments.map((s) => ({ name: s.name, description: s.description || '', criteria: s.criteria || '' })))
      }
      if (Array.isArray(data?.strata) && data.strata.length > 0) {
        setStrataDraft(data.strata.map((s) => ({ name: s.name, description: s.description || '', weight: String(s.weight) })))
      }
    } else {
      setChecks([])
    }
    setResponses(respRes.status === 'fulfilled' && Array.isArray(respRes.value.data) ? respRes.value.data : [])
    setAggregations([])
  }

  useEffect(() => {
    refresh()
  }, [])

  useEffect(() => {
    loadDetails(selectedSurveyId)
  }, [selectedSurveyId])

  const createSurvey = async () => {
    if (!title.trim()) { setStatus('', 'Naslov ankete je obavezan.'); return }
    if (questions.length === 0) { setStatus('', 'Dodaj bar jedno pitanje.'); return }
    for (let i = 0; i < questions.length; i++) {
      const q = questions[i]
      if (!q.text.trim()) { setStatus('', `Pitanje ${i + 1}: tekst je obavezan.`); return }
      if (isChoice(q.type)) {
        const opts = q.options.map((o) => o.trim()).filter(Boolean)
        if (opts.length < 2) { setStatus('', `Pitanje ${i + 1}: potrebne su najmanje 2 opcije.`); return }
      }
      if (q.type === 'NUMBER' && q.minValue !== '' && q.maxValue !== '' && Number(q.minValue) > Number(q.maxValue)) {
        setStatus('', `Pitanje ${i + 1}: minimum ne može biti veći od maksimuma.`); return
      }
    }
    setLoading(true)
    setStatus('', '')
    try {
      await ZZSApi.createSurvey({
        title: title.trim(),
        description: description.trim(),
        questions: questions.map((q, i) => {
          const base: SurveyQuestion = { text: q.text.trim(), type: q.type, required: q.required, orderIndex: i + 1 }
          if (isChoice(q.type)) base.options = q.options.map((o) => o.trim()).filter(Boolean)
          if (q.type === 'NUMBER') {
            base.minValue = q.minValue === '' ? null : Number(q.minValue)
            base.maxValue = q.maxValue === '' ? null : Number(q.maxValue)
          }
          return base
        }),
      })
      setTitle('')
      setDescription('')
      setQuestions([emptyQuestion()])
      setSurveyPage(0)
      await refresh()
      setStatus('Anketa je uspešno kreirana.')
    } catch {
      setStatus('', 'Kreiranje ankete nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  const saveSample = async () => {
    if (!selectedSurveyId) { setStatus('', 'Izaberi anketu za uzorak.'); return }
    const segs: SampleSegment[] = segmentsDraft
      .map((s) => ({ name: s.name.trim(), description: s.description.trim(), criteria: s.criteria.trim() }))
      .filter((s) => s.name)
    const strs: SampleStratum[] = strataDraft
      .map((s) => ({ name: s.name.trim(), description: s.description.trim(), weight: Number(s.weight) || 0 }))
      .filter((s) => s.name)
    if (segs.length === 0) { setStatus('', 'Dodaj bar jedan segment.'); return }
    if (strs.length === 0) { setStatus('', 'Dodaj bar jedan sloj (stratum).'); return }
    if (Math.abs(weightSum - 1) > 0.01) { setStatus('', `Zbir težina slojeva mora biti 1.0 (trenutno ${weightSum.toFixed(2)}).`); return }

    setLoading(true)
    setStatus('', '')
    try {
      await ZZSApi.configureSample(selectedSurveyId, {
        targetPopulation: targetPopulation.trim(),
        sampleSize,
        selectionMethod: selectionMethod.trim(),
        segments: segs,
        strata: strs,
      })
      await loadDetails(selectedSurveyId)
      setStatus('Uzorak je sačuvan (segmentacija, stratifikacija, reprezentativnost).')
    } catch {
      setStatus('', 'Čuvanje uzorka nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  const sendSurvey = async () => {
    if (!selectedSurveyId) { setStatus('', 'Izaberi anketu za slanje.'); return }
    const list = recipients.split(',').map((x) => x.trim()).filter(Boolean)
    if (list.length === 0) { setStatus('', 'Unesi bar jedan email primaoca.'); return }
    setLoading(true)
    setStatus('', '')
    try {
      await ZZSApi.sendSurveyByEmail(selectedSurveyId, {
        subject: 'Poziv za ucesce u anketi',
        body: 'Pozivamo vas da popunite anketu putem e-Uprava portala.',
        recipients: list,
      })
      setStatus(`Anketa je evidentirana kao poslata na ${list.length} adresa.`)
    } catch {
      setStatus('', 'Slanje ankete nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  const closeSurvey = async () => {
    if (!selectedSurveyId) { setStatus('', 'Izaberi anketu za zatvaranje.'); return }
    setLoading(true)
    setStatus('', '')
    try {
      await ZZSApi.closeSurvey(selectedSurveyId)
      await refresh()
      await loadDetails(selectedSurveyId)
      setStatus('Anketa je zatvorena i odgovori su agregirani.')
    } catch {
      setStatus('', 'Zatvaranje ankete nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  const runAnalytics = async () => {
    if (!selectedSurveyId) { setStatus('', 'Izaberi anketu za analizu.'); return }
    setLoading(true)
    setStatus('', '')
    try {
      const res = await ZZSApi.runSurveyAnalytics(selectedSurveyId)
      setAggregations(Array.isArray(res.data?.results) ? res.data.results : [])
      setStatus('Analiza odgovora je završena.')
    } catch {
      setStatus('', 'Analiza nije uspela (možda nema odgovora).')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>🗂 Upravljanje anketama</h1>
        <p>Kreiranje anketa, upravljanje uzorkom, slanje, zatvaranje i analiza odgovora.</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="table-container">
        <div className="table-header"><h2>Sve ankete ({surveys.length})</h2></div>
        <div className="table-wrapper">
          <table>
            <thead><tr><th>Naslov</th><th>Status</th><th>Kreirana</th><th>Zatvorena</th></tr></thead>
            <tbody>
              {pagedSurveys.length === 0 ? <tr><td colSpan={4}>Nema anketa.</td></tr> : pagedSurveys.map((s) => (
                <tr key={s.id} onClick={() => setSelectedSurveyId(s.id)} style={{ cursor: 'pointer', background: s.id === selectedSurveyId ? 'rgba(0,0,0,0.04)' : undefined }}>
                  <td>{s.title}</td>
                  <td>{statusBadge(s.status)}</td>
                  <td>{fmtDateTime(s.createdAt)}</td>
                  <td>{s.closedAt ? fmtDateTime(s.closedAt) : '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '12px 20px' }}>
          <button className="btn btn-secondary btn-sm" disabled={page <= 0} onClick={() => setSurveyPage(page - 1)}>← Prethodna</button>
          <span className="empty-state-subtext">Strana {page + 1} od {totalPages}</span>
          <button className="btn btn-secondary btn-sm" disabled={page >= totalPages - 1} onClick={() => setSurveyPage(page + 1)}>Sledeća →</button>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Kreiranje ankete</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group"><label className="form-label">Naslov ankete</label><input className="form-input" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Anketa o bezbednosti" /></div>
            <div className="form-group"><label className="form-label">Opis</label><input className="form-input" value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Kratak opis ankete" /></div>
          </div>

          <div className="section-label">Pitanja ({questions.length}/{MAX_QUESTIONS})</div>

          {questions.map((q, i) => (
            <div key={i} className="card" style={{ padding: 14, marginBottom: 10, border: '1px solid rgba(0,0,0,0.08)', borderRadius: 8 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8 }}>
                <strong>Pitanje {i + 1}</strong>
                <button className="btn btn-danger btn-sm" disabled={questions.length <= 1} onClick={() => removeQuestion(i)}>Ukloni</button>
              </div>
              <div className="form-row">
                <div className="form-group">
                  <label className="form-label">Tekst pitanja</label>
                  <input className="form-input" value={q.text} onChange={(e) => updateQuestion(i, { text: e.target.value })} placeholder="Unesite pitanje" />
                </div>
                <div className="form-group">
                  <label className="form-label">Tip pitanja</label>
                  <select className="form-input" value={q.type} onChange={(e) => changeType(i, e.target.value as QuestionType)}>
                    {(Object.keys(TYPE_LABELS) as QuestionType[]).map((t) => <option key={t} value={t}>{TYPE_LABELS[t]}</option>)}
                  </select>
                </div>
              </div>
              {isChoice(q.type) && (
                <div className="form-group">
                  <label className="form-label">Ponuđeni odgovori (min. 2)</label>
                  {q.options.map((opt, oi) => (
                    <div key={oi} style={{ display: 'flex', gap: 8, marginBottom: 6 }}>
                      <input className="form-input" value={opt} onChange={(e) => updateOption(i, oi, e.target.value)} placeholder={`Opcija ${oi + 1}`} />
                      <button className="btn btn-secondary btn-sm" disabled={q.options.length <= 2} onClick={() => removeOption(i, oi)}>–</button>
                    </div>
                  ))}
                  <button className="btn btn-secondary btn-sm" onClick={() => addOption(i)}>+ Dodaj opciju</button>
                </div>
              )}
              {q.type === 'NUMBER' && (
                <div className="form-row">
                  <div className="form-group"><label className="form-label">Minimum</label><input className="form-input" type="number" value={q.minValue} onChange={(e) => updateQuestion(i, { minValue: e.target.value })} placeholder="npr. 1" /></div>
                  <div className="form-group"><label className="form-label">Maksimum</label><input className="form-input" type="number" value={q.maxValue} onChange={(e) => updateQuestion(i, { maxValue: e.target.value })} placeholder="npr. 5" /></div>
                </div>
              )}
              {q.type === 'BOOLEAN' && <div className="empty-state-subtext">Ispitanik bira DA ili NE.</div>}
              {q.type === 'TEXT' && <div className="empty-state-subtext">Ispitanik upisuje slobodan tekstualni odgovor.</div>}
              <label style={{ display: 'flex', gap: 8, alignItems: 'center', marginTop: 8 }}>
                <input type="checkbox" checked={q.required} onChange={(e) => updateQuestion(i, { required: e.target.checked })} />
                <span>Obavezno pitanje</span>
              </label>
            </div>
          ))}

          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-secondary" disabled={questions.length >= MAX_QUESTIONS} onClick={addQuestion}>+ Dodaj pitanje</button>
            <button className="btn btn-primary" disabled={loading} onClick={createSurvey}>Kreiraj anketu</button>
          </div>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Izabrana anketa i uzorak</h2></div>
        <div className="page-form">
          <div className="form-group">
            <label className="form-label">Izaberi anketu</label>
            <select className="form-input" value={selectedSurveyId} onChange={(e) => setSelectedSurveyId(e.target.value)}>
              <option value="">Izaberi anketu</option>
              {surveys.map((s) => <option key={s.id} value={s.id}>{s.title} · {s.status}</option>)}
            </select>
          </div>
          <div className="form-row">
            <div className="form-group"><label className="form-label">Ciljna populacija</label><input className="form-input" value={targetPopulation} onChange={(e) => setTargetPopulation(e.target.value)} /></div>
            <div className="form-group"><label className="form-label">Veličina uzorka</label><input className="form-input" type="number" min={1} value={sampleSize} onChange={(e) => setSampleSize(Number(e.target.value) || 1)} /></div>
          </div>
          <div className="form-group">
            <label className="form-label">Metod selekcije</label>
            <select className="form-input" value={selectionMethod} onChange={(e) => setSelectionMethod(e.target.value)}>
              {SELECTION_METHODS.map((m) => <option key={m} value={m}>{m}</option>)}
            </select>
          </div>

          <div className="form-group">
            <label className="form-label">Segmenti ciljne grupe</label>
            {segmentsDraft.map((s, i) => (
              <div key={i} className="form-row" style={{ marginBottom: 6 }}>
                <input className="form-input" value={s.name} onChange={(e) => updateSegment(i, { name: e.target.value })} placeholder="Naziv segmenta" />
                <input className="form-input" value={s.criteria} onChange={(e) => updateSegment(i, { criteria: e.target.value })} placeholder="Kriterijum (npr. age BETWEEN 18 AND 35)" />
                <button className="btn btn-secondary btn-sm" disabled={segmentsDraft.length <= 1} onClick={() => removeSegment(i)}>–</button>
              </div>
            ))}
            <button className="btn btn-secondary btn-sm" onClick={addSegment}>+ Dodaj segment</button>
          </div>

          <div className="form-group">
            <label className="form-label">Slojevi (stratumi) i težine — zbir mora biti 1.0</label>
            {strataDraft.map((s, i) => (
              <div key={i} className="form-row" style={{ marginBottom: 6 }}>
                <input className="form-input" value={s.name} onChange={(e) => updateStratum(i, { name: e.target.value })} placeholder="Naziv sloja (npr. Urbano)" />
                <input className="form-input" type="number" step="0.05" min="0" max="1" value={s.weight} onChange={(e) => updateStratum(i, { weight: e.target.value })} placeholder="Težina (0–1)" />
                <button className="btn btn-secondary btn-sm" disabled={strataDraft.length <= 1} onClick={() => removeStratum(i)}>–</button>
              </div>
            ))}
            <div style={{ display: 'flex', gap: 10, alignItems: 'center', flexWrap: 'wrap' }}>
              <button className="btn btn-secondary btn-sm" onClick={addStratum}>+ Dodaj sloj</button>
              <span style={{ fontWeight: 700, color: Math.abs(weightSum - 1) <= 0.01 ? '#1a7f37' : '#b42318' }}>Zbir težina: {weightSum.toFixed(2)}</span>
            </div>
          </div>

          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-secondary" disabled={loading || !selectedSurveyId} onClick={saveSample}>Sačuvaj uzorak</button>
            <button className="btn btn-secondary" disabled={loading || !selectedSurveyId} onClick={sendSurvey}>Pošalji mejlom</button>
            <button className="btn btn-secondary" disabled={loading || !selectedSurveyId} onClick={runAnalytics}>Pokreni analitiku</button>
            <button className="btn btn-danger" disabled={loading || !selectedSurveyId} onClick={closeSurvey}>Zatvori anketu</button>
          </div>
          <div className="form-group" style={{ marginTop: 4 }}>
            <label className="form-label">Primaoci (odvojeni zarezom)</label>
            <input className="form-input" value={recipients} onChange={(e) => setRecipients(e.target.value)} />
          </div>
        </div>
      </div>

      {selectedSurveyId && (
        <>
          <div className="table-container">
            <div className="table-header"><h2>Planirana alokacija uzorka po slojevima</h2></div>
            <div className="table-wrapper">
              <table>
                <thead><tr><th>Sloj</th><th>Težina</th><th>Planirani broj ispitanika</th></tr></thead>
                <tbody>
                  {allocation.map((a, i) => (
                    <tr key={i}><td>{a.name}</td><td>{a.weight.toFixed(2)}</td><td>{a.count}</td></tr>
                  ))}
                  <tr><td><strong>Ukupno</strong></td><td><strong>{weightSum.toFixed(2)}</strong></td><td><strong>{allocation.reduce((s, a) => s + a.count, 0)}</strong> / {sampleSize}</td></tr>
                </tbody>
              </table>
            </div>
          </div>

          <div className="table-container">
            <div className="table-header"><h2>Kontrola reprezentativnosti</h2></div>
            <div className="table-wrapper">
              <table>
                <thead><tr><th>Metrika</th><th>Očekivano</th><th>Izmereno</th><th>Status</th></tr></thead>
                <tbody>
                  {checks.length === 0 ? <tr><td colSpan={4}>Nema provera (sačuvaj uzorak da se izračunaju).</td></tr> : checks.map((c, i) => (
                    <tr key={i}><td>{c.metricName}</td><td>{c.expectedValue}</td><td>{c.actualValue}</td><td>{c.passed ? '✅ Zadovoljava' : '⚠️ Ne zadovoljava'}</td></tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          <div className="table-container">
            <div className="table-header"><h2>Prikupljeni odgovori ({responses.length}) — poslednjih {RESPONSES_LIMIT}</h2></div>
            <div className="table-wrapper">
              <table>
                <thead><tr><th>Anonimni token</th><th>Anonimizovano</th><th>Vreme</th></tr></thead>
                <tbody>
                  {responses.length === 0 ? <tr><td colSpan={3}>Još nema odgovora.</td></tr> : responses.slice(0, RESPONSES_LIMIT).map((r) => (
                    <tr key={r.id}><td style={{ fontFamily: 'monospace', fontSize: 12 }}>{r.anonymousToken.slice(0, 16)}…</td><td>{r.anonymized ? 'Da' : 'Ne'}</td><td>{fmtDateTime(r.submittedAt)}</td></tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          {aggregations.length > 0 && (
            <div className="table-container">
              <div className="table-header"><h2>Rezultat analize</h2></div>
              <div className="table-wrapper">
                <table>
                  <thead><tr><th>Pitanje / metrika</th><th>Rezultat</th></tr></thead>
                  <tbody>
                    {aggregations.map((a) => (
                      <tr key={a.id}><td style={{ maxWidth: 340 }}>{a.metricName}</td><td>{renderMetricValue(a.metricValue)}</td></tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  )
}
