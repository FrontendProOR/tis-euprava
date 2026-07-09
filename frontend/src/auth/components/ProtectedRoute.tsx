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

  const role = auth.user.role
  const path = location.pathname
  const isZzsPath = path.startsWith('/zzs')

  // ZZS analyst: only the ZZS service.
  if (role === 'ZZS_ANALYST' && !isZzsPath) {
    return <Navigate to="/zzs" replace />
  }

  // MUP officer: only the MUP service, never ZZS.
  if (role === 'MUP_OFFICER' && isZzsPath) {
    return <Navigate to="/" replace />
  }

  // Citizen: MUP pages plus only the survey-respond channel inside ZZS.
  if (role === 'CITIZEN' && isZzsPath && path !== '/zzs/survey-respond') {
    return <Navigate to="/" replace />
  }

  return <Outlet />
}

export default ProtectedRoute
