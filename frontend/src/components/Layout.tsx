import { useContext } from 'react'
import { Outlet, NavLink, useLocation } from 'react-router-dom'
import { AuthContext } from '../auth/context/AuthContext'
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
  { to: '/offenses',     label: 'Prekršaji',     icon: '🚔', officerOnly: true },
  { to: '/mup-reports',  label: 'Izveštaji ZZS', icon: '📑', officerOnly: true },
  { to: '/payments',     label: 'Plaćanja',      icon: '💳', officerOnly: false },
  { to: '/certificates', label: 'Sertifikati',   icon: '📜', officerOnly: false, citizenOnly: true },
  { to: '/zzs/survey-respond', label: 'Ankete',   icon: '📝', officerOnly: false, citizenOnly: true },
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
  '/offenses':       'Prekršaji i krivična dela',
  '/mup-reports':    'Izveštaji ZZS-a',
  '/payments':       'Plaćanja',
  '/certificates':   'Sertifikati',
  '/zzs':            'ZZS Servis',
  '/zzs/surveys':    'Ankete',
  '/zzs/imports':    'MUP Uvoz Podataka',
  '/zzs/reports':    'Izveštaji i Dashboard',
  '/zzs/analytics':  'Statistička Analitika',
  '/zzs/survey-respond': 'Popunjavanje Ankete',
}

const Layout = () => {
  const auth = useContext(AuthContext)
  const location = useLocation()
  const isCitizen = auth?.user?.role === 'CITIZEN'

  const handleLogout = () => {
    auth?.logout()
    window.location.href = '/login'
  }

  const links = (auth?.service === 'MUP' ? NAV_MUP : NAV_ZZS)
    .filter(l => !(l.officerOnly && isCitizen))
    .filter(l => !(l.citizenOnly && !isCitizen))

  const serviceBadgeClass = (auth?.service === 'MUP' ? 'mup' : 'zzs')
  const initials = auth?.user?.username?.charAt(0)?.toUpperCase() ?? '?'
  const roleLabel = isCitizen ? 'Građanin' : 'Službenik'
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
          <div className="service-switcher">
            <div className="service-switcher-label">Aktivni servis</div>
            <div style={{ color: '#fff', fontWeight: 700, marginTop: 4 }}>
              {auth?.service === 'MUP' ? '🏛 MUP — Građani' : '📊 ZZS — Statistika'}
            </div>
          </div>
        </div>
      </aside>

      <div className="content">
        <header className="header">
          <div className="header-left">
            <span className="header-page-title">{pageTitle}</span>
          </div>
          <div className="header-right">
            {auth?.user?.firstName && (
              <span className="header-user-name">
                {auth.user.firstName} {auth.user.lastName}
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
