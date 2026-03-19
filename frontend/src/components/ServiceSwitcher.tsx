import { useContext } from 'react'
import { useNavigate } from 'react-router-dom'
import { AuthContext } from '../auth/context/AuthContext'

const ServiceSwitcher = () => {
  const auth = useContext(AuthContext)
  const navigate = useNavigate()
  if (!auth) return null
  const { service, switchService } = auth

  const handleSwitch = () => {
    const nextService = service === 'MUP' ? 'ZZS' : 'MUP'
    switchService(nextService)
    navigate(nextService === 'MUP' ? '/' : '/zzs/analytics')
  }

  return (
    <div className="service-switcher">
      <div className="service-switcher-label">Aktivni servis</div>
      <button
        className="service-switcher-button"
        onClick={handleSwitch}
      >
        {service === 'MUP' ? 'Pređi na ZZS' : 'Pređi na MUP'}
      </button>
    </div>
  )
}

export default ServiceSwitcher
