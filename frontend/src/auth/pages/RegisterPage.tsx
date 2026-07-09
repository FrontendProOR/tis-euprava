import React, { useState } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import { SSOApi } from '../../api/sso.api'
import { MUPApi } from '../../api/mup.api'
import { validateJMBG, validatePhoneNumber, validateDateOfBirth, validateCity, validatePostalCode } from '../../shared/utils/validation'
import '../../styles/login.css'

const RegisterPage = () => {
  const [formData, setFormData] = useState({
    email: '',
    username: '',
    password: '',
    firstName: '',
    lastName: '',
    role: 'CITIZEN',
    jmbg: '',
    dateOfBirth: '',
    phoneNumber: '',
    street: '',
    streetNumber: '',
    city: '',
    postalCode: '',
    municipality: '',
  })

  const [error, setError] = useState('')
  const [success, setSuccess] = useState('')
  const [fieldErrors, setFieldErrors] = useState<{ [key: string]: string }>({})
  const [loading, setLoading] = useState(false)
  const navigate = useNavigate()

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
    setFormData(prev => ({ ...prev, [e.target.name]: e.target.value }))
  }

  const isCitizenRole = formData.role === 'CITIZEN'

  const getApiErrorMessage = (err: any, fallback: string) => {
    const data = err?.response?.data
    if (typeof data?.error === 'string' && data.error.trim()) return data.error.trim()
    if (typeof data === 'string' && data.trim()) return data.trim()
    if (typeof data?.message === 'string' && data.message.trim()) return data.message.trim()
    if (typeof err?.message === 'string' && err.message.trim()) return err.message.trim()
    return fallback
  }

  const handleRegisterSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setSuccess('')

    const errs: Record<string, string> = {}
    if (!formData.email.trim()) errs.email = 'Obavezno'
    if (!formData.username.trim()) errs.username = 'Obavezno'
    if (!formData.password.trim()) errs.password = 'Obavezno'
    if (formData.password && formData.password.length < 6) errs.password = 'Lozinka mora imati najmanje 6 karaktera'
    
    if (formData.role === 'CITIZEN') {
      if (!formData.firstName.trim()) errs.firstName = 'Obavezno'
      if (!formData.lastName.trim()) errs.lastName = 'Obavezno'
    }
    
    if (formData.role === 'CITIZEN') {
      // Use validation utilities for better error messages
      const jmbgErr = validateJMBG(formData.jmbg)
      if (jmbgErr) errs.jmbg = jmbgErr
      
      const dobErr = validateDateOfBirth(formData.dateOfBirth)
      if (dobErr) errs.dateOfBirth = dobErr
      
      const phoneErr = validatePhoneNumber(formData.phoneNumber)
      if (phoneErr) errs.phoneNumber = phoneErr
      
      const cityErr = validateCity(formData.city)
      if (cityErr) errs.city = cityErr
      
      const postalErr = validatePostalCode(formData.postalCode)
      if (postalErr) errs.postalCode = postalErr
      
      if (!formData.street.trim()) errs.street = 'Obavezno'
      if (!formData.streetNumber.trim()) errs.streetNumber = 'Obavezno'
      if (!formData.municipality.trim()) errs.municipality = 'Obavezno'
    }
    
    if (formData.email && !/^[^@\s]+@[^@\s]+\.[^@\s]+$/.test(formData.email)) errs.email = 'Neispravan email'

    if (Object.keys(errs).length) {
      setFieldErrors(errs)
      setError('Molimo ispravite greške u obrascu')
      return
    }

    setFieldErrors({})
    setLoading(true)

    try {
      const isOfficer = formData.role === 'MUP_OFFICER' || formData.role === 'ZZS_ANALYST'
      const firstName = formData.firstName.trim() || (isOfficer ? 'Službenik' : '')
      const lastName = formData.lastName.trim() || (formData.role === 'ZZS_ANALYST' ? 'ZZS' : isOfficer ? 'MUP' : '')

      const user = await SSOApi.register({
        email: formData.email.trim(),
        username: formData.username.trim(),
        password: formData.password,
        firstName,
        lastName,
        role: formData.role,
      })

      if (formData.role === 'CITIZEN') {
        const tokenResp = await SSOApi.login({
          username: formData.username.trim(),
          password: formData.password,
        })

        localStorage.setItem('access_token', tokenResp.token.accessToken)

        const profileSeed = {
          jmbg: formData.jmbg.trim(),
          dateOfBirth: formData.dateOfBirth.trim(),
          phoneNumber: formData.phoneNumber.trim(),
          street: formData.street.trim(),
          number: formData.streetNumber.trim(),
          city: formData.city.trim(),
          postalCode: formData.postalCode.trim(),
          municipality: formData.municipality.trim(),
        }

        localStorage.setItem(`profile_seed_${user.id}`, JSON.stringify(profileSeed))

        try {
          await MUPApi.saveCitizenProfile(user.id, {
            userId: user.id,
            jmbg: formData.jmbg.trim(),
            dateOfBirth: formData.dateOfBirth.trim(),
            phoneNumber: formData.phoneNumber.trim(),
            address: {
              street: formData.street.trim(),
              number: formData.streetNumber.trim(),
              city: formData.city.trim(),
              postal_code: formData.postalCode.trim(),
              municipality: formData.municipality.trim(),
            },
          })
          localStorage.removeItem(`profile_seed_${user.id}`)
        } catch {
        }

        localStorage.removeItem('access_token')
      }

      setSuccess('Registracija je uspešna. Sada možeš da se prijaviš.')
      setTimeout(() => navigate('/login'), 1200)
    } catch (err: any) {
      setError(getApiErrorMessage(err, 'Greška pri registraciji'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-container">
      <div className="login-card" style={{ maxWidth: '520px' }}>
        <div className="login-card-header">
          <span className="gov-crest">🏛</span>
          <h1>Republika Srbija</h1>
          <p className="login-subtitle">e-Uprava Portal</p>
        </div>

        <div className="login-header">
          <h2>Registracija</h2>
          <p>Kreiranje naloga za pristup servisima državne uprave</p>
        </div>

        {error && <div className="alert alert-error" style={{ margin: '10px 36px 0' }}>{error}</div>}
        {success && <div className="alert alert-success" style={{ margin: '10px 36px 0' }}>{success}</div>}

        <form onSubmit={handleRegisterSubmit}>
          <div className="register-sections">
            <div>
              <div className="section-title">Podaci za nalog</div>
              <div className="form-group">
                <label htmlFor="email">Email *</label>
                <input
                  id="email"
                  name="email"
                  type="email"
                  value={formData.email}
                  onChange={handleChange}
                  disabled={loading}
                  className={`form-input${fieldErrors.email ? ' error' : ''}`}
                  placeholder="ime@primer.rs"
                />
                {fieldErrors.email && <span className="field-error">{fieldErrors.email}</span>}
              </div>

              <div className="form-row-2">
                <div className="form-group">
                  <label htmlFor="username">Korisničko ime *</label>
                  <input
                    id="username"
                    name="username"
                    type="text"
                    value={formData.username}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.username ? ' error' : ''}`}
                  />
                  {fieldErrors.username && <span className="field-error">{fieldErrors.username}</span>}
                </div>

                <div className="form-group">
                  <label htmlFor="password">Lozinka *</label>
                  <input
                    id="password"
                    name="password"
                    type="password"
                    value={formData.password}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.password ? ' error' : ''}`}
                  />
                  {fieldErrors.password && <span className="field-error">{fieldErrors.password}</span>}
                </div>
              </div>

              <div className="form-group">
                <label htmlFor="role">Uloga *</label>
                <select
                  id="role"
                  name="role"
                  value={formData.role}
                  onChange={handleChange}
                  disabled={loading}
                  className="form-input"
                >
                  <option value="CITIZEN">Građanin</option>
                  <option value="MUP_OFFICER">Službenik MUP</option>
                  <option value="ZZS_ANALYST">Službenik ZZS</option>
                </select>
              </div>
            </div>

            {isCitizenRole && <div>
              <div className="section-title">Lični podaci</div>
              <div className="form-row-2">
                <div className="form-group">
                  <label htmlFor="firstName">Ime *</label>
                  <input
                    id="firstName"
                    name="firstName"
                    type="text"
                    value={formData.firstName}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.firstName ? ' error' : ''}`}
                  />
                  {fieldErrors.firstName && <span className="field-error">{fieldErrors.firstName}</span>}
                </div>

                <div className="form-group">
                  <label htmlFor="lastName">Prezime *</label>
                  <input
                    id="lastName"
                    name="lastName"
                    type="text"
                    value={formData.lastName}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.lastName ? ' error' : ''}`}
                  />
                  {fieldErrors.lastName && <span className="field-error">{fieldErrors.lastName}</span>}
                </div>
              </div>

              <div className="form-row-2">
                <div className="form-group">
                  <label htmlFor="jmbg">JMBG *</label>
                  <input
                    id="jmbg"
                    name="jmbg"
                    type="text"
                    maxLength={13}
                    placeholder="1234567890123"
                    value={formData.jmbg}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.jmbg ? ' error' : ''}`}
                  />
                  {fieldErrors.jmbg && <span className="field-error">{fieldErrors.jmbg}</span>}
                </div>

                <div className="form-group">
                  <label htmlFor="dateOfBirth">Datum rođenja *</label>
                  <input
                    id="dateOfBirth"
                    name="dateOfBirth"
                    type="date"
                    value={formData.dateOfBirth}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.dateOfBirth ? ' error' : ''}`}
                  />
                  {fieldErrors.dateOfBirth && <span className="field-error">{fieldErrors.dateOfBirth}</span>}
                </div>
              </div>

              <div className="form-group">
                <label htmlFor="phoneNumber">Broj telefona *</label>
                <input
                  id="phoneNumber"
                  name="phoneNumber"
                  type="tel"
                  placeholder="+381 60 123 4567"
                  value={formData.phoneNumber}
                  onChange={handleChange}
                  disabled={loading}
                  className={`form-input${fieldErrors.phoneNumber ? ' error' : ''}`}
                />
                {fieldErrors.phoneNumber && <span className="field-error">{fieldErrors.phoneNumber}</span>}
              </div>
            </div>}

            {isCitizenRole && <div>
              <div className="section-title">Adresa stanovanja</div>
              <div className="form-row-3">
                <div className="form-group">
                  <label htmlFor="street">Ulica *</label>
                  <input
                    id="street"
                    name="street"
                    type="text"
                    placeholder="Ulica Pere Petrovića"
                    value={formData.street}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.street ? ' error' : ''}`}
                  />
                  {fieldErrors.street && <span className="field-error">{fieldErrors.street}</span>}
                </div>

                <div className="form-group">
                  <label htmlFor="streetNumber">Broj *</label>
                  <input
                    id="streetNumber"
                    name="streetNumber"
                    type="text"
                    placeholder="12a"
                    value={formData.streetNumber}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.streetNumber ? ' error' : ''}`}
                  />
                  {fieldErrors.streetNumber && <span className="field-error">{fieldErrors.streetNumber}</span>}
                </div>

                <div className="form-group">
                  <label htmlFor="city">Grad *</label>
                  <input
                    id="city"
                    name="city"
                    type="text"
                    placeholder="Beograd"
                    value={formData.city}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.city ? ' error' : ''}`}
                  />
                  {fieldErrors.city && <span className="field-error">{fieldErrors.city}</span>}
                </div>
              </div>

              <div className="form-row-2">
                <div className="form-group">
                  <label htmlFor="postalCode">Poštanski broj *</label>
                  <input
                    id="postalCode"
                    name="postalCode"
                    type="text"
                    placeholder="11000"
                    value={formData.postalCode}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.postalCode ? ' error' : ''}`}
                  />
                  {fieldErrors.postalCode && <span className="field-error">{fieldErrors.postalCode}</span>}
                </div>

                <div className="form-group">
                  <label htmlFor="municipality">Opština *</label>
                  <input
                    id="municipality"
                    name="municipality"
                    type="text"
                    placeholder="Vračar"
                    value={formData.municipality}
                    onChange={handleChange}
                    disabled={loading}
                    className={`form-input${fieldErrors.municipality ? ' error' : ''}`}
                  />
                  {fieldErrors.municipality && <span className="field-error">{fieldErrors.municipality}</span>}
                </div>
              </div>
            </div>}
          </div>

          <div style={{ padding: '16px 36px 0' }}>
            <button className="btn btn-primary btn-block" type="submit" disabled={loading}>
              {loading ? 'Registracija u toku...' : '→ Registrujte se'}
            </button>
          </div>
        </form>

        <div className="login-footer">
          Već imate nalog? <Link to="/login">Prijavite se</Link>
        </div>
      </div>
    </div>
  )
}

export default RegisterPage
