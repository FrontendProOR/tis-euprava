import React, { useContext, useEffect, useState } from 'react'
import { AuthContext } from '../auth/context/AuthContext'
import { MUPApi } from '../api/mup.api'
import { validateProfile, validateJMBG, validatePhoneNumber, validateDateOfBirth, validateCity, validatePostalCode, validateEmail, validateFirstName, validateLastName } from '../shared/utils/validation'
import type { ValidationError } from '../shared/utils/validation'
import { KIND_LABEL, labelForOffenseType } from '../shared/utils/offenses'
import { formatCurrency } from '../shared/utils/requestWorkflow'
import '../styles/dashboard.css'

const EMPTY_PROFILE = {
  firstName: '',
  lastName: '',
  email: '',
  jmbg: '',
  dateOfBirth: '',
  phoneNumber: '',
  street: '',
  number: '',
  city: '',
  postalCode: '',
  municipality: '',
}

export default function ProfilePage() {
  const auth = useContext(AuthContext)
  const isCitizen = auth?.user?.role === 'CITIZEN'
  const [formData, setFormData] = useState(EMPTY_PROFILE)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')
  const [validationErrors, setValidationErrors] = useState<ValidationError>({})
  const [offenses, setOffenses] = useState<any[]>([])

  useEffect(() => {
    if (!isCitizen) return
    MUPApi.listMyOffenses()
      .then((r) => setOffenses(Array.isArray(r.data) ? r.data : []))
      .catch(() => setOffenses([]))
  }, [isCitizen, auth?.user?.id])

  // Load from localStorage or from API
  useEffect(() => {
    const loadProfile = async () => {
      if (!auth?.user?.id) return
      if (!isCitizen) {
        setFormData(EMPTY_PROFILE)
        setLoading(false)
        return
      }
      setLoading(true)
      setError('')
      try {
        // Try to load from API first
        const res = await MUPApi.getCitizenProfile(auth.user.id)
        const profile = res.data
        const newData = {
          firstName: profile?.first_name ?? '',
          lastName: profile?.last_name ?? '',
          email: profile?.email ?? '',
          jmbg: profile?.jmbg ?? '',
          dateOfBirth: profile?.date_of_birth ? new Date(profile.date_of_birth).toISOString().slice(0, 10) : '',
          phoneNumber: profile?.phone_number ?? '',
          street: profile?.address?.street ?? '',
          number: profile?.address?.number ?? '',
          city: profile?.address?.city ?? '',
          postalCode: profile?.address?.postal_code ?? profile?.address?.postalCode ?? '',
          municipality: profile?.address?.municipality ?? '',
        }
        setFormData(newData)
        // Save to localStorage
        localStorage.setItem(`profile_draft_${auth.user.id}`, JSON.stringify(newData))
      } catch {
        const seedRaw = localStorage.getItem(`profile_seed_${auth.user.id}`)
        if (seedRaw) {
          try {
            const seed = JSON.parse(seedRaw)
            const seededData = {
              firstName: seed?.firstName ?? auth?.user?.firstName ?? '',
              lastName: seed?.lastName ?? auth?.user?.lastName ?? '',
              email: seed?.email ?? auth?.user?.email ?? '',
              jmbg: seed?.jmbg ?? '',
              dateOfBirth: seed?.dateOfBirth ?? '',
              phoneNumber: seed?.phoneNumber ?? '',
              street: seed?.street ?? '',
              number: seed?.number ?? '',
              city: seed?.city ?? '',
              postalCode: seed?.postalCode ?? '',
              municipality: seed?.municipality ?? '',
            }
            setFormData(seededData)

            if (seededData.jmbg && seededData.dateOfBirth && seededData.city) {
              try {
                await MUPApi.saveCitizenProfile(auth.user.id, {
                  userId: auth.user.id,
                  firstName: seededData.firstName,
                  lastName: seededData.lastName,
                  email: seededData.email,
                  jmbg: seededData.jmbg,
                  dateOfBirth: seededData.dateOfBirth,
                  phoneNumber: seededData.phoneNumber,
                  address: {
                    street: seededData.street,
                    number: seededData.number,
                    city: seededData.city,
                    postal_code: seededData.postalCode,
                    municipality: seededData.municipality,
                  },
                })
                localStorage.removeItem(`profile_seed_${auth.user.id}`)
              } catch {
              }
            }
            setLoading(false)
            return
          } catch {
          }
        }

        // If API fails, try to load from localStorage
        const cached = localStorage.getItem(`profile_draft_${auth.user.id}`)
        if (cached) {
          try {
            setFormData(JSON.parse(cached))
          } catch {
            setFormData(EMPTY_PROFILE)
          }
        } else {
          setFormData(EMPTY_PROFILE)
        }
      } finally {
        setLoading(false)
      }
    }

    loadProfile()
  }, [auth?.user?.id, isCitizen])

  const handleChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = event.target
    const newData = { ...formData, [name]: value }
    setFormData(newData)
    
    // Real-time validation
    let fieldError = ''
    switch (name) {
      case 'firstName':
        fieldError = validateFirstName(value)
        break
      case 'lastName':
        fieldError = validateLastName(value)
        break
      case 'email':
        fieldError = validateEmail(value)
        break
      case 'jmbg':
        fieldError = validateJMBG(value)
        break
      case 'phoneNumber':
        fieldError = validatePhoneNumber(value)
        break
      case 'dateOfBirth':
        fieldError = validateDateOfBirth(value)
        break
      case 'city':
        fieldError = validateCity(value)
        break
      case 'postalCode':
        fieldError = validatePostalCode(value)
        break
      default:
        break
    }
    
    if (fieldError) {
      setValidationErrors((prev) => ({ ...prev, [name]: fieldError }))
    } else {
      setValidationErrors((prev) => {
        const { [name]: _, ...rest } = prev
        return rest
      })
    }

    // Save to localStorage as draft
    if (auth?.user?.id) {
      localStorage.setItem(`profile_draft_${auth.user.id}`, JSON.stringify(newData))
    }
  }

  const handleSubmit = async (event: React.FormEvent) => {
    event.preventDefault()
    if (!auth?.user?.id) return
    if (!isCitizen) return

    // Validate entire profile
    const errors = validateProfile(formData)
    if (Object.values(errors).some((e) => e !== '')) {
      setValidationErrors(errors)
      setError('Popunite sve obavezne polje ispravno')
      return
    }

    setSaving(true)
    setError('')
    setMessage('')

    try {
      await MUPApi.saveCitizenProfile(auth.user.id, {
        userId: auth.user.id,
        firstName: formData.firstName,
        lastName: formData.lastName,
        email: formData.email,
        jmbg: formData.jmbg,
        dateOfBirth: formData.dateOfBirth,
        phoneNumber: formData.phoneNumber,
        address: {
          street: formData.street,
          number: formData.number,
          city: formData.city,
          postal_code: formData.postalCode,
          municipality: formData.municipality,
        },
      })
      setMessage('✅ Profil građanina je uspešno sačuvan. Sada možete podneti zahteve.')
      setValidationErrors({})
      // Clear draft after successful save
      localStorage.removeItem(`profile_draft_${auth.user.id}`)
    } catch (requestError: any) {
      const status = requestError?.response?.status
      const message = String(requestError?.response?.data?.error || '').toLowerCase()
      if (status === 403 && message.includes('forbidden')) {
        setError('❌ Greška: Nemate dozvolu da sačuvate ovaj profil.')
      } else {
        setError(requestError?.response?.data?.error || requestError?.response?.data || requestError?.message || 'Greška pri čuvanju profila')
      }
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return (
      <div className="dashboard">
        <div className="loading">Učitavanje profila...</div>
      </div>
    )
  }

  if (!isCitizen) {
    return (
      <div className="dashboard">
        <div className="dashboard-header">
          <h1>🪪 Moj profil</h1>
          <p>Podaci ulogovanog službenika</p>
        </div>

        <div className="table-container" style={{ maxWidth: '820px' }}>
          <div className="table-header"><h2>Nalog</h2></div>
          <div className="page-form">
            <div className="form-row">
              <div className="form-group">
                <label className="form-label">Korisničko ime</label>
                <input className="form-input" value={auth?.user?.username || ''} readOnly />
              </div>
              <div className="form-group">
                <label className="form-label">Uloga</label>
                <input className="form-input" value={auth?.user?.role || ''} readOnly />
              </div>
            </div>
            <div className="form-row">
              <div className="form-group">
                <label className="form-label">Ime</label>
                <input className="form-input" value={auth?.user?.firstName || ''} readOnly />
              </div>
              <div className="form-group">
                <label className="form-label">Prezime</label>
                <input className="form-input" value={auth?.user?.lastName || ''} readOnly />
              </div>
            </div>
            <div className="form-group">
              <label className="form-label">Email</label>
              <input className="form-input" value={auth?.user?.email || ''} readOnly />
            </div>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="dashboard">
      <div className="dashboard-header">
        <h1>🪪 Moj profil</h1>
        <p>Dopunite podatke potrebne za MUP usluge i obradu zahteva</p>
      </div>

      {message && <div className="alert alert-success">{message}</div>}
      {error && <div className="alert alert-error">{error}</div>}

      <div className="table-container">
        <div className="table-header"><h2>Lični i adresni podaci</h2></div>
        <form className="page-form" onSubmit={handleSubmit}>
          <div className="section-label">Osnovni podaci</div>
          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Ime *</label>
              <input className="form-input" name="firstName" value={formData.firstName} onChange={handleChange} placeholder="Vaše ime" style={{ borderColor: validationErrors.firstName ? 'var(--danger)' : 'inherit' }} />
              {validationErrors.firstName && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.firstName}</div>}
            </div>
            <div className="form-group">
              <label className="form-label">Prezime *</label>
              <input className="form-input" name="lastName" value={formData.lastName} onChange={handleChange} placeholder="Vaše prezime" style={{ borderColor: validationErrors.lastName ? 'var(--danger)' : 'inherit' }} />
              {validationErrors.lastName && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.lastName}</div>}
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">Email *</label>
            <input className="form-input" name="email" type="email" value={formData.email} onChange={handleChange} placeholder="vase.ime@email.com" style={{ borderColor: validationErrors.email ? 'var(--danger)' : 'inherit' }} />
            {validationErrors.email && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.email}</div>}
          </div>

          <hr className="section-divider" />
          <div className="section-label">Lični podaci</div>
          <div className="form-row">
            <div className="form-group">
              <label className="form-label">JMBG *</label>
              <input className="form-input" name="jmbg" maxLength={13} value={formData.jmbg} onChange={handleChange} placeholder="13 cifara" style={{ borderColor: validationErrors.jmbg ? 'var(--danger)' : 'inherit' }} />
              {validationErrors.jmbg && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.jmbg}</div>}
            </div>
            <div className="form-group">
              <label className="form-label">Datum rođenja *</label>
              <input className="form-input" name="dateOfBirth" type="date" value={formData.dateOfBirth} onChange={handleChange} style={{ borderColor: validationErrors.dateOfBirth ? 'var(--danger)' : 'inherit' }} />
              {validationErrors.dateOfBirth && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.dateOfBirth}</div>}
            </div>
          </div>

          <div className="form-group">
            <label className="form-label">Broj telefona *</label>
            <input className="form-input" name="phoneNumber" value={formData.phoneNumber} onChange={handleChange} placeholder="+381601234567 ili 0601234567" style={{ borderColor: validationErrors.phoneNumber ? 'var(--danger)' : 'inherit' }} />
            {validationErrors.phoneNumber && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.phoneNumber}</div>}
          </div>

          <hr className="section-divider" />
          <div className="section-label">Adresa *</div>

          <div className="form-row-3">
            <div className="form-group">
              <label className="form-label">Ulica *</label>
              <input className="form-input" name="street" value={formData.street} onChange={handleChange} style={{ borderColor: validationErrors.street ? 'var(--danger)' : 'inherit' }} />
              {validationErrors.street && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.street}</div>}
            </div>
            <div className="form-group">
              <label className="form-label">Broj *</label>
              <input className="form-input" name="number" value={formData.number} onChange={handleChange} style={{ borderColor: validationErrors.number ? 'var(--danger)' : 'inherit' }} />
              {validationErrors.number && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.number}</div>}
            </div>
            <div className="form-group">
              <label className="form-label">Grad *</label>
              <input className="form-input" name="city" value={formData.city} onChange={handleChange} style={{ borderColor: validationErrors.city ? 'var(--danger)' : 'inherit' }} />
              {validationErrors.city && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.city}</div>}
            </div>
          </div>

          <div className="form-row">
            <div className="form-group">
              <label className="form-label">Poštanski broj *</label>
              <input className="form-input" name="postalCode" value={formData.postalCode} onChange={handleChange} placeholder="5-6 cifara" style={{ borderColor: validationErrors.postalCode ? 'var(--danger)' : 'inherit' }} />
              {validationErrors.postalCode && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.postalCode}</div>}
            </div>
            <div className="form-group">
              <label className="form-label">Opština *</label>
              <input className="form-input" name="municipality" value={formData.municipality} onChange={handleChange} style={{ borderColor: validationErrors.municipality ? 'var(--danger)' : 'inherit' }} />
              {validationErrors.municipality && <div style={{ color: 'var(--danger)', fontSize: '12px', marginTop: '4px' }}>⚠️ {validationErrors.municipality}</div>}
            </div>
          </div>

          <div style={{ marginTop: '20px' }}>
            <button className="btn btn-primary" type="submit" disabled={saving || Object.values(validationErrors).some(e => e !== '')}>
              {saving ? '⏳ Čuvanje profila...' : '💾 Sačuvaj profil'}
            </button>
          </div>
        </form>
      </div>

      <div className="table-container">
        <div className="table-header"><h2>Moji prekršaji i krivična dela ({offenses.length})</h2></div>
        <div className="table-wrapper">
          <table>
            <thead>
              <tr><th>Vrsta</th><th>Tip</th><th>Datum</th><th>Opis</th><th>Iznos kazne</th><th>Status</th></tr>
            </thead>
            <tbody>
              {offenses.length === 0 ? (
                <tr><td colSpan={6}>Nemate evidentiranih prekršaja ni krivičnih dela.</td></tr>
              ) : offenses.map((o) => (
                <tr key={o.id}>
                  <td>{KIND_LABEL[o.kind] ?? o.kind}</td>
                  <td>{labelForOffenseType(o.offenseType)}</td>
                  <td>{o.referenceDate ? new Date(o.referenceDate).toLocaleDateString('sr-RS') : '—'}</td>
                  <td>{o.description || '—'}</td>
                  <td>{formatCurrency(o.fineAmount)}</td>
                  <td>{o.status === 'PAID' ? '✅ Plaćeno' : '⏳ Neplaćeno'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        {offenses.some((o) => o.status !== 'PAID' && Number(o.fineAmount) > 0) && (
          <div className="empty-state-subtext" style={{ padding: '12px 20px' }}>
            Neplaćene kazne možete platiti na stranici <strong>„Zahtevi"</strong>.
          </div>
        )}
      </div>
    </div>
  )
}
