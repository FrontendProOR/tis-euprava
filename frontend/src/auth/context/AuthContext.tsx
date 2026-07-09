import { createContext, useState, useEffect } from 'react'
import type { ReactNode } from 'react'
import type { User } from '../../api/sso.api'
import { STORAGE_KEYS } from '../../config/env'
import type { Service } from '../../config/env'

interface AuthContextType {
  user: User | null
  accessToken: string | null
  service: Service
  hydrated: boolean
  login(user: User, accessToken: string, refreshToken: string): void
  logout(): void
  switchService(to: Service): void
}

export const AuthContext = createContext<AuthContextType | undefined>(undefined)

// The active service is strictly derived from the user's role — there is no manual
// switching. ZZS analysts use only the ZZS service; everyone else uses MUP.
const roleToService = (u: User | null): Service => (u?.role === 'ZZS_ANALYST' ? 'ZZS' : 'MUP')

export const AuthProvider = ({ children }: { children: ReactNode }) => {
  const [user, setUser] = useState<User | null>(() => {
    const storedUser = localStorage.getItem(STORAGE_KEYS.USER)
    if (!storedUser) return null
    try {
      return JSON.parse(storedUser)
    } catch {
      return null
    }
  })
  const [accessToken, setAccessToken] = useState<string | null>(() => {
    return localStorage.getItem(STORAGE_KEYS.ACCESS_TOKEN)
  })
  const [hydrated, setHydrated] = useState(false)

  useEffect(() => {
    setHydrated(true)
  }, [])

  const service = roleToService(user)

  const login = (u: User, at: string, rt: string) => {
    setUser(u)
    setAccessToken(at)
    localStorage.setItem(STORAGE_KEYS.ACCESS_TOKEN, at)
    localStorage.setItem(STORAGE_KEYS.REFRESH_TOKEN, rt)
    localStorage.setItem(STORAGE_KEYS.USER, JSON.stringify(u))
    localStorage.setItem(STORAGE_KEYS.CURRENT_SERVICE, roleToService(u))
  }

  const logout = () => {
    setUser(null)
    setAccessToken(null)
    localStorage.removeItem(STORAGE_KEYS.ACCESS_TOKEN)
    localStorage.removeItem(STORAGE_KEYS.REFRESH_TOKEN)
    localStorage.removeItem(STORAGE_KEYS.USER)
    localStorage.removeItem(STORAGE_KEYS.CURRENT_SERVICE)
  }

  // Deprecated: kept for interface compatibility. Service is derived from role.
  const switchService = (_to: Service) => {}

  return (
    <AuthContext.Provider value={{ user, accessToken, service, hydrated, login, logout, switchService }}>
      {children}
    </AuthContext.Provider>
  )
}
