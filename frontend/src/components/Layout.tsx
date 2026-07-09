import { useContext } from 'react'
import { Outlet, NavLink, useLocation } from 'react-router-dom'
import { AuthContext } from '../auth/context/AuthContext'
import { SSOApi } from '../api/sso.api'
import ServiceSwitcher from './ServiceSwitcher'
import '../styles/layout.css'

type NavItem = {
  to: string
  label: string
  icon: string
  officerOnly: boolean
  citizenOnly?: boolean
}

const NAV_MUP: NavItem[] = [
  { to: '/', label: 'Pregled',      icon: '🏠', officerOnly: false },
  { to: '/profile',      label: 'Moj Profil',   icon: '🪪', officerOnly: false },
  { to: '/citizens',     label: 'Građani',       icon: '👥', officerOnly: true },
  { to: '/requests',     label: 'Zahtevi',       icon: '📋', officerOnly: false },
  { to: '/appointments', label: 'Termini',       icon: '📅', officerOnly: false },
  { to: '/payments',     label: 'Plaćanja',      icon: '💳', officerOnly: false },
  { to: '/certificates', label: 'Sertifikati',   icon: '📜', officerOnly: false, citizenOnly: true },
]

const NAV_ZZS: NavItem[] = [
  { to: '/zzs',               label: 'Pregled',          icon: '🏠', officerOnly: false },
  { to: '/zzs/surveys',       label: 'Ankete',           icon: '🗂', officerOnly: true },
  { to: '/zzs/imports',       label: 'MUP Uvoz',         icon: '📥', officerOnly: true },
  { to: '/zzs/reports',       label: 'Izveštaji',        icon: '📈', officerOnly: true },
  { to: '/zzs/analytics',     label: 'Analitika',        icon: '📊', officerOnly: true },
  { to: '/zzs/survey-respond', label: 'Popuni Anketu',   icon: '📝', officerOnly: false, citizenOnly: true },
]

const PAGE_TITLES: Record<string, string> = {
  '/':               'Pregled',
  '/profile':        'Moj Profil',
  '/citizens':       'Građani',
  '/requests':       'Zahtevi za Dokumente',
  '/appointments':   'Termini',
  '/payments':       'Plaćanja',
  '/certificates':   'Sertifikati',
  '/zzs':            'ZZS Servis',
  '/zzs/surveys':    'Ankete',
  '/zzs/imports':    'MUP Uvoz Podataka',
  '/zzs/reports':    'Izveštaji i Dashboard',
  '/zzs/operations': 'ZZS Operacije',
  '/zzs/analytics':  'Statistička Analitika',
  '/zzs/survey-respond': 'Popunjavanje Ankete',
}

const Layout = () => {
  const auth = useContext(AuthContext)
  const location = useLocation()
  const isCitizen = auth?.user?.role === 'CITIZEN'

  const roleLabel = auth?.user?.role === 'MUP_OFFICER'
    ? 'MUP službenik'
    : auth?.user?.role === 'ZZS_ANALYST'
      ? 'ZZS analitičar'
      : 'Građanin'

  const fullName = auth?.user?.firstName && auth?.user?.lastName
    ? `${auth.user.firstName} ${auth.user.lastName}`
    : ''

  const handleLogout = async () => {
    try {
      await SSOApi.logout()
    } catch {
      // Local cleanup below is authoritative even if remote logout fails.
    }
    auth?.logout()
    window.location.href = '/login'
  }

  const links = (auth?.service === 'MUP' ? NAV_MUP : NAV_ZZS)
    .filter(l => !(l.officerOnly && isCitizen))
    .filter(l => !(l.citizenOnly && !isCitizen))

  const serviceBadgeClass = (auth?.service === 'MUP' ? 'mup' : 'zzs')
  const initials = auth?.user?.username?.charAt(0)?.toUpperCase() ?? '?'
  const pageTitle = PAGE_TITLES[location.pathname] ?? 'e-Uprava Portal'

  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="sidebar-brand-top">
          <div className="sidebar-brand-crest">🏛</div>
          <div className="sidebar-brand-text">
            <span className="brand-republic">REPUBLIKA SRBIJA</span>
            <span className="brand-service">e-Uprava Portal</span>
          </div>
          <span className={`sidebar-service-badge ${serviceBadgeClass}`}>
            {auth?.service}
          </span>
        </div>

        <div className="sidebar-user">
          <div className="sidebar-user-avatar">{initials}</div>
          <div className="sidebar-user-info">
            <span className="user-name">{auth?.user?.username}</span>
            <span className="user-role">{roleLabel}</span>
          </div>
        </div>

        <nav className="sidebar-nav">
          <div className="nav-section-label">Navigacija</div>
          <ul className="menu-list">
            {links.map(l => (
              <li key={l.to}>
                <NavLink
                  to={l.to}
                  end={l.to === '/'}
                  className={({ isActive }) => `menu-link${isActive ? ' active' : ''}`}
                >
                  <span className="menu-icon">{l.icon}</span>
                  <span className="menu-text">{l.label}</span>
                </NavLink>
              </li>
            ))}
          </ul>
        </nav>

        <div className="sidebar-footer">
          <ServiceSwitcher />
        </div>
      </aside>

      <div className="content">
        <header className="header">
          <div className="header-left">
            <span className="header-page-title">{pageTitle}</span>
          </div>
          <div className="header-right">
            <span className="header-user-name">
              Korisnik: <strong>{auth?.user?.username || '-'}</strong>
            </span>
            <span className="header-user-name">
              Uloga: <strong>{roleLabel}</strong>
            </span>
            {fullName && (
              <span className="header-user-name">
                Ime i prezime: <strong>{fullName}</strong>
              </span>
            )}
            <button className="btn btn-secondary btn-sm" onClick={handleLogout}>
              Odjava
            </button>
          </div>
        </header>
        <main className="main-content">
          <Outlet />
        </main>
      </div>
    </div>
  )
}

export default Layout
