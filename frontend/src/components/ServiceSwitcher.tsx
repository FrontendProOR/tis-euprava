import { useContext } from 'react'
import { useNavigate } from 'react-router-dom'
import { AuthContext } from '../auth/context/AuthContext'

const ServiceSwitcher = () => {
  const auth = useContext(AuthContext)
  const navigate = useNavigate()
  if (!auth) return null
  const { service, switchService, user } = auth
  const isZZSAnalyst = user?.role === 'ZZS_ANALYST'

  const handleSwitch = () => {
    if (isZZSAnalyst) return

    const nextService = service === 'MUP' ? 'ZZS' : 'MUP'
    switchService(nextService)
    navigate(nextService === 'MUP' ? '/' : '/zzs')
  }

  return (
    <div className="service-switcher">
      <div className="service-switcher-label">Aktivni servis</div>
      {isZZSAnalyst ? (
        <div className="empty-state-subtext" style={{ color: '#fff' }}>
          ZZS analitičar koristi samo ZZS servis.
        </div>
      ) : (
        <button
          className="service-switcher-button"
          onClick={handleSwitch}
        >
          {service === 'MUP' ? 'Pređi na ZZS' : 'Pređi na MUP'}
        </button>
      )}
    </div>
  )
}

export default ServiceSwitcher
