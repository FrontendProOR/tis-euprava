import { useContext } from 'react'
import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { AuthContext } from '../context/AuthContext'

const ProtectedRoute = () => {
  const auth = useContext(AuthContext)
  const location = useLocation()
  if (!auth || !auth.hydrated) {
    return null
  }
  if (!auth.user) {
    return <Navigate to="/login" replace />
  }

  if (auth.user.role === 'ZZS_ANALYST' && !location.pathname.startsWith('/zzs')) {
    return <Navigate to="/zzs" replace />
  }

  if (auth.user.role === 'CITIZEN' && location.pathname === '/zzs/operations') {
    return <Navigate to="/zzs/survey-respond" replace />
  }

  return <Outlet />
}

export default ProtectedRoute
