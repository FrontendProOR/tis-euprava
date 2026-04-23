import { useEffect, useState } from 'react'
import { ZZSApi, type Survey } from '../../api/zzs.api'
import '../../styles/dashboard.css'

export default function ZZSSurveysPage() {
  const [surveys, setSurveys] = useState<Survey[]>([])
  const [selectedSurveyId, setSelectedSurveyId] = useState('')

  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [questionA, setQuestionA] = useState('Koliko ste zadovoljni bezbednoscu u saobracaju?')
  const [questionB, setQuestionB] = useState('Koji je najveci problem u saobracaju u vasoj opstini?')
  const [recipients, setRecipients] = useState('analitika@zzs.rs,mup@uprava.rs')

  const [targetPopulation, setTargetPopulation] = useState('Punoletni gradjani Republike Srbije')
  const [sampleSize, setSampleSize] = useState(400)
  const [selectionMethod, setSelectionMethod] = useState('Stratified random sampling')

  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const setStatus = (ok: string, err = '') => {
    setSuccess(ok)
    setError(err)
  }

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

  useEffect(() => {
    refresh()
  }, [])

  const createSurvey = async () => {
    if (!title.trim() || !questionA.trim() || !questionB.trim()) {
      setStatus('', 'Naslov i oba pitanja su obavezni.')
      return
    }

    setLoading(true)
    setStatus('', '')
    try {
      await ZZSApi.createSurvey({
        title: title.trim(),
        description: description.trim(),
        questions: [
          {
            text: questionA.trim(),
            type: 'SINGLE_CHOICE',
            required: true,
            orderIndex: 1,
            options: ['Nisko', 'Srednje', 'Visoko'],
          },
          {
            text: questionB.trim(),
            type: 'TEXT',
            required: true,
            orderIndex: 2,
            options: [],
          },
        ],
      })
      setTitle('')
      setDescription('')
      await refresh()
      setStatus('Anketa je uspešno kreirana.')
    } catch {
      setStatus('', 'Kreiranje ankete nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  const saveSample = async () => {
    if (!selectedSurveyId) {
      setStatus('', 'Izaberi anketu za uzorak.')
      return
    }

    setLoading(true)
    setStatus('', '')
    try {
      await ZZSApi.configureSample(selectedSurveyId, {
        targetPopulation: targetPopulation.trim(),
        sampleSize,
        selectionMethod: selectionMethod.trim(),
        segments: [
          { name: 'Starost 18-35', description: 'Mladi gradjani', criteria: 'age BETWEEN 18 AND 35' },
          { name: 'Starost 36-65', description: 'Srednja starosna grupa', criteria: 'age BETWEEN 36 AND 65' },
        ],
        strata: [
          { name: 'Urbano', description: 'Gradovi', weight: 0.6 },
          { name: 'Ruralno', description: 'Sela', weight: 0.4 },
        ],
      })
      setStatus('Uzorak je sačuvan (segmentacija, stratifikacija, reprezentativnost).')
    } catch {
      setStatus('', 'Čuvanje uzorka nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  const sendSurvey = async () => {
    if (!selectedSurveyId) {
      setStatus('', 'Izaberi anketu za slanje.')
      return
    }

    const list = recipients.split(',').map((x) => x.trim()).filter(Boolean)
    if (list.length === 0) {
      setStatus('', 'Unesi bar jedan email primaoca.')
      return
    }

    setLoading(true)
    setStatus('', '')
    try {
      await ZZSApi.sendSurveyByEmail(selectedSurveyId, {
        subject: 'Poziv za ucesce u anketi',
        body: 'Pozivamo vas da popunite anketu putem e-Uprava portala.',
        recipients: list,
      })
      setStatus('Anketa je evidentirana kao poslata mejlom.')
    } catch {
      setStatus('', 'Slanje ankete nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  const closeSurvey = async () => {
    if (!selectedSurveyId) {
      setStatus('', 'Izaberi anketu za zatvaranje.')
      return
    }

    setLoading(true)
    setStatus('', '')
    try {
      await ZZSApi.closeSurvey(selectedSurveyId)
      await refresh()
      setStatus('Anketa je zatvorena.')
    } catch {
      setStatus('', 'Zatvaranje ankete nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>🗂 Upravljanje Anketama</h1>
        <p>Stavke 1.1, 1.2, 1.2.1, 1.2.2, 1.2.3, 1.3 i 1.4 iz dijagrama.</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="table-container">
        <div className="table-header"><h2>Kreiranje ankete</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Naslov ankete</label>
              <input className="form-input" value={title} onChange={(e) => setTitle(e.target.value)} placeholder="Anketa o bezbednosti" />
            </div>
            <div className="form-group">
              <label className="form-label">Opis</label>
              <input className="form-input" value={description} onChange={(e) => setDescription(e.target.value)} placeholder="Kratak opis ankete" />
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">Pitanje 1 (single choice)</label>
            <input className="form-input" value={questionA} onChange={(e) => setQuestionA(e.target.value)} />
          </div>
          <div className="form-group">
            <label className="form-label">Pitanje 2 (tekst)</label>
            <input className="form-input" value={questionB} onChange={(e) => setQuestionB(e.target.value)} />
          </div>

          <div>
            <button className="btn btn-primary" disabled={loading} onClick={createSurvey}>Kreiraj anketu</button>
          </div>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Aktivna anketa i uzorak</h2></div>
        <div className="page-form">
          <div className="form-group">
            <label className="form-label">Izaberi anketu</label>
            <select className="form-input" value={selectedSurveyId} onChange={(e) => setSelectedSurveyId(e.target.value)}>
              <option value="">Izaberi anketu</option>
              {surveys.map((s) => <option key={s.id} value={s.id}>{s.title} · {s.status}</option>)}
            </select>
          </div>

          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Ciljna populacija</label>
              <input className="form-input" value={targetPopulation} onChange={(e) => setTargetPopulation(e.target.value)} />
            </div>
            <div className="form-group">
              <label className="form-label">Veličina uzorka</label>
              <input className="form-input" type="number" min={1} value={sampleSize} onChange={(e) => setSampleSize(Number(e.target.value) || 1)} />
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">Metod selekcije</label>
            <input className="form-input" value={selectionMethod} onChange={(e) => setSelectionMethod(e.target.value)} />
          </div>

          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-secondary" disabled={loading || !selectedSurveyId} onClick={saveSample}>Sačuvaj uzorak</button>
            <button className="btn btn-secondary" disabled={loading} onClick={refresh}>Osveži listu</button>
          </div>
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Slanje i zatvaranje ankete</h2></div>
        <div className="page-form">
          <div className="form-group">
            <label className="form-label">Primaoci (zarez)</label>
            <input className="form-input" value={recipients} onChange={(e) => setRecipients(e.target.value)} />
          </div>

          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            <button className="btn btn-secondary" disabled={loading || !selectedSurveyId} onClick={sendSurvey}>Pošalji anketu mejlom</button>
            <button className="btn btn-danger" disabled={loading || !selectedSurveyId} onClick={closeSurvey}>Zatvori anketu</button>
          </div>
        </div>
      </div>
    </div>
  )
}
