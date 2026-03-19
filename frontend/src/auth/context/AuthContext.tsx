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
  const [service, setService] = useState<Service>(() => {
    return (localStorage.getItem(STORAGE_KEYS.CURRENT_SERVICE) as Service) || 'MUP'
  })

  useEffect(() => {
    setHydrated(true)
  }, [])

  const login = (u: User, at: string, rt: string) => {
    setUser(u)
    setAccessToken(at)
    localStorage.setItem(STORAGE_KEYS.ACCESS_TOKEN, at)
    localStorage.setItem(STORAGE_KEYS.REFRESH_TOKEN, rt)
    localStorage.setItem(STORAGE_KEYS.USER, JSON.stringify(u))
  }

  const logout = () => {
    setUser(null)
    setAccessToken(null)
    localStorage.removeItem(STORAGE_KEYS.ACCESS_TOKEN)
    localStorage.removeItem(STORAGE_KEYS.REFRESH_TOKEN)
    localStorage.removeItem(STORAGE_KEYS.USER)
  }

  const switchService = (to: Service) => {
    setService(to)
    localStorage.setItem(STORAGE_KEYS.CURRENT_SERVICE, to)
  }

  return (
    <AuthContext.Provider value={{ user, accessToken, service, hydrated, login, logout, switchService }}>
      {children}
    </AuthContext.Provider>
  )
}
