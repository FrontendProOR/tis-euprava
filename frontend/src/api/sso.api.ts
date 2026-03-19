import { API_CONFIG, AUTH_ENDPOINTS, STORAGE_KEYS } from '../config/env'
import axios from 'axios'

export interface LoginRequest {
  username: string
  password: string
}

export interface RegisterRequest {
  email: string
  username: string
  password: string
  firstName: string
  lastName: string
  role?: string
}

export interface User {
  id: string
  username: string
  email?: string
  firstName?: string
  lastName?: string
  role: string
  active: boolean
}

export interface TokenResponse {
  token: {
    accessToken: string
    refreshToken: string
    expiresAt: string
  }
  user: User
}

/**
 * SSO API client - bez interceptora za login jer trebamo direkt pristup
 */
const ssoClient = axios.create({
  baseURL: API_CONFIG.SSO,
  headers: {
    'Content-Type': 'application/json',
  },
})

export const SSOApi = {
  /**
   * Ulogovati se
   */
  login: async (credentials: LoginRequest): Promise<TokenResponse> => {
    const response = await ssoClient.post<TokenResponse>(AUTH_ENDPOINTS.LOGIN, credentials)
    return response.data
  },

  /**
   * Registrovati se
   */
  register: async (data: RegisterRequest): Promise<User> => {
    const response = await ssoClient.post<User>(AUTH_ENDPOINTS.REGISTER, data)
    return response.data
  },

  /**
   * Odjava
   */
  logout: async (): Promise<void> => {
    const refreshToken = localStorage.getItem(STORAGE_KEYS.REFRESH_TOKEN)
    if (refreshToken) {
      try {
        await ssoClient.post(AUTH_ENDPOINTS.LOGOUT, { refreshToken }, {
          headers: {
            Authorization: `Bearer ${localStorage.getItem(STORAGE_KEYS.ACCESS_TOKEN)}`,
          },
        })
      } catch {
        // Ignore errors, cleanu up local storage anyway
      }
    }
  },

  /**
   * Osvežiranje tokena
   */
  refresh: async (refreshToken: string): Promise<TokenResponse> => {
    const response = await ssoClient.post<TokenResponse>(AUTH_ENDPOINTS.REFRESH, { refreshToken })
    return response.data
  },

  /**
   * Dobijanje sadašnjeg korisnika
   */
  me: async (): Promise<User> => {
    const token = localStorage.getItem(STORAGE_KEYS.ACCESS_TOKEN)
    if (!token) {
      throw new Error('No access token')
    }
    const response = await ssoClient.get<User>(AUTH_ENDPOINTS.ME, {
      headers: {
        Authorization: `Bearer ${token}`,
      },
    })
    return response.data
  },
}
