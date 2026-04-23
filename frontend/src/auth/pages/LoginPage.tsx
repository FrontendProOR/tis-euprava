import React, { useState, useContext } from 'react'
import { useNavigate, Link } from 'react-router-dom'
import { AuthContext } from '../context/AuthContext'
import { SSOApi } from '../../api/sso.api'
import { MUPApi } from '../../api/mup.api'
import '../../styles/login.css'

const LoginPage = () => {
  const auth = useContext(AuthContext)
  const [identity, setIdentity] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const navigate = useNavigate()

  const getApiErrorMessage = (err: any, fallback: string) => {
    const data = err?.response?.data
    if (typeof data?.error === 'string' && data.error.trim()) return data.error.trim()
    if (typeof data?.message === 'string' && data.message.trim()) return data.message.trim()
    if (typeof err?.message === 'string' && err.message.trim()) return err.message.trim()
    return fallback
  }

  const isCitizenProfileComplete = (profile: any) => {
    const address = profile?.address || {}
    return Boolean(
      profile?.jmbg &&
      profile?.date_of_birth &&
      profile?.phone_number &&
      address?.street &&
      address?.number &&
      address?.city
    )
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()

    if (!identity.trim() || !password.trim()) {
      setError('Email ili korisničko ime i lozinka su obavezni')
      return
    }

    setLoading(true)
    setError('')

    try {
      const res = await SSOApi.login({ username: identity.trim(), password })

      const initialService = res.user?.role === 'ZZS_ANALYST' ? 'ZZS' : 'MUP'
      auth?.switchService(initialService)
      auth?.login(res.user, res.token.accessToken, res.token.refreshToken)

      if (res.user?.role === 'CITIZEN') {
        try {
          const profileRes = await MUPApi.getCitizenProfile(res.user.id)
          if (isCitizenProfileComplete(profileRes.data)) {
            navigate('/')
          } else {
            navigate('/profile')
          }
        } catch {
          navigate('/profile')
        }
      } else if (res.user?.role === 'ZZS_ANALYST') {
        navigate('/zzs')
      } else {
        navigate('/')
      }
    } catch (err: any) {
      setError(getApiErrorMessage(err, 'Neuspešna prijava. Proverite kredencijale.'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-container">
      <div className="login-card">
        <div className="login-card-header">
          <span className="gov-crest">🏛</span>
          <h1>Republika Srbija</h1>
          <p className="login-subtitle">e-Uprava Portal</p>
        </div>

        <div className="login-header">
          <h2>Prijava</h2>
          <p>Pristup servisima državne uprave</p>
        </div>

        {error && <div className="alert alert-error" style={{ margin: '12px 36px 0' }}>{error}</div>}

        <form onSubmit={handleSubmit} className="login-form">
          <div className="form-group">
            <label htmlFor="username-input">Email ili korisničko ime</label>
            <input
              id="username-input"
              type="text"
              value={identity}
              onChange={(e: React.ChangeEvent<HTMLInputElement>) => setIdentity(e.target.value)}
              disabled={loading}
              autoFocus
              autoComplete="username"
              className="form-input"
              placeholder="Unesite email ili korisničko ime"
            />
          </div>

          <div className="form-group">
            <label htmlFor="password-input">Lozinka</label>
            <input
              id="password-input"
              type="password"
              value={password}
              onChange={(e: React.ChangeEvent<HTMLInputElement>) => setPassword(e.target.value)}
              disabled={loading}
              autoComplete="current-password"
              className="form-input"
              placeholder="Unesite lozinku"
            />
          </div>

          <button className="btn btn-primary btn-block" type="submit" disabled={loading} style={{ marginTop: '6px' }}>
            {loading ? 'Prijava u toku...' : '→ Prijavite se'}
          </button>
        </form>

        <div className="login-footer">
          Nemate nalog? <Link to="/register">Registrujte se</Link>
        </div>
      </div>
    </div>
  )
}

export default LoginPage
