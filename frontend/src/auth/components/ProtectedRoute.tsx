import { useContext } from 'react'
import { Navigate, Outlet } from 'react-router-dom'
import { AuthContext } from '../context/AuthContext'

const ProtectedRoute = () => {
  const auth = useContext(AuthContext)
  if (!auth || !auth.hydrated) {
    return null
  }
  if (!auth.user) {
    return <Navigate to="/login" replace />
  }
  return <Outlet />
}

export default ProtectedRoute
