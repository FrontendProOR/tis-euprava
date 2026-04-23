import { useEffect, useMemo, useState } from 'react'
import { ZZSApi, type Survey, type SurveyQuestion } from '../../api/zzs.api'
import '../../styles/dashboard.css'

type AnswersMap = Record<string, string>

export default function ZZSSurveyRespondPage() {
  const [surveys, setSurveys] = useState<Survey[]>([])
  const [selectedSurveyId, setSelectedSurveyId] = useState('')
  const [questions, setQuestions] = useState<SurveyQuestion[]>([])
  const [answers, setAnswers] = useState<AnswersMap>({})
  const [respondentEmail, setRespondentEmail] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')

  const selectedSurvey = useMemo(() => surveys.find((s) => s.id === selectedSurveyId) || null, [selectedSurveyId, surveys])

  const loadSurveys = async () => {
    setLoading(true)
    setError('')
    try {
      const list = await ZZSApi.listSurveys().then((r) => Array.isArray(r.data) ? r.data : [])
      const active = list.filter((s) => s.status === 'ACTIVE')
      setSurveys(active)
      if (!selectedSurveyId && active.length > 0) {
        setSelectedSurveyId(active[0].id)
      }
    } catch {
      setError('Nije moguce ucitati ankete.')
    } finally {
      setLoading(false)
    }
  }

  const loadSurveyDetails = async (surveyId: string) => {
    if (!surveyId) {
      setQuestions([])
      return
    }

    setLoading(true)
    setError('')
    try {
      const res = await ZZSApi.getSurvey(surveyId)
      const list = Array.isArray(res.data?.questions) ? res.data.questions : []
      setQuestions(list)
      setAnswers({})
    } catch {
      setError('Nije moguce ucitati pitanja ankete.')
      setQuestions([])
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadSurveys()
  }, [])

  useEffect(() => {
    if (selectedSurveyId) {
      loadSurveyDetails(selectedSurveyId)
    }
  }, [selectedSurveyId])

  const submit = async () => {
    if (!selectedSurveyId) {
      setError('Izaberi anketu.')
      return
    }

    const missing = questions.find((q) => q.required && !String(answers[q.id || ''] || '').trim())
    if (missing) {
      setError('Popuni sva obavezna pitanja.')
      return
    }

    setLoading(true)
    setError('')
    setSuccess('')
    try {
      await ZZSApi.submitSurveyResponse(selectedSurveyId, {
        respondentEmail,
        metadata: { region: 'RS', municipality: 'N/A', ageGroup: 'N/A', gender: 'N/A' },
        answers: questions.map((q) => ({ questionId: q.id || '', value: answers[q.id || ''] || '' })),
      })
      setSuccess('Anketa je uspesno popunjena. Hvala na ucescu.')
      setAnswers({})
    } catch {
      setError('Slanje odgovora nije uspelo.')
    } finally {
      setLoading(false)
    }
  }

  if (loading && surveys.length === 0) {
    return <div className="loading">Ucitavanje anketa...</div>
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>📝 Popunjavanje ankete</h1>
        <p>Gradjanski kanal za stavku 3.1.</p>
      </div>

      {error && <div className="alert alert-error">{error}</div>}
      {success && <div className="alert alert-success">{success}</div>}

      <div className="table-container">
        <div className="table-header"><h2>Izbor aktivne ankete</h2></div>
        <div className="page-form">
          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Anketa</label>
              <select className="form-input" value={selectedSurveyId} onChange={(e) => setSelectedSurveyId(e.target.value)}>
                <option value="">Izaberi anketu</option>
                {surveys.map((s) => <option key={s.id} value={s.id}>{s.title}</option>)}
              </select>
            </div>
            <div className="form-group">
              <label className="form-label">Email (opciono)</label>
              <input className="form-input" type="email" value={respondentEmail} onChange={(e) => setRespondentEmail(e.target.value)} placeholder="ime@primer.rs" />
            </div>
          </div>
          {selectedSurvey && <div className="empty-state-subtext">Opis: {selectedSurvey.description || 'Nema opisa'}</div>}
        </div>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Pitanja</h2></div>
        <div className="page-form">
          {questions.length === 0 ? (
            <div className="empty-state"><div className="empty-state-text">Nema aktivnih pitanja.</div></div>
          ) : questions.map((q) => {
            const key = q.id || ''
            const value = answers[key] || ''
            return (
              <div key={key} className="form-group">
                <label className="form-label">{q.text}{q.required ? ' *' : ''}</label>
                {q.type === 'SINGLE_CHOICE' && Array.isArray(q.options) && q.options.length > 0 ? (
                  <select className="form-input" value={value} onChange={(e) => setAnswers((prev) => ({ ...prev, [key]: e.target.value }))}>
                    <option value="">Izaberi</option>
                    {q.options.map((opt) => <option key={opt} value={opt}>{opt}</option>)}
                  </select>
                ) : (
                  <input className="form-input" value={value} onChange={(e) => setAnswers((prev) => ({ ...prev, [key]: e.target.value }))} />
                )}
              </div>
            )
          })}

          <button className="btn btn-primary" disabled={loading || !selectedSurveyId || questions.length === 0} onClick={submit}>Posalji odgovore</button>
        </div>
      </div>
    </div>
  )
}
