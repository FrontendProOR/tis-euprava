import axios from 'axios'
import type { AxiosInstance } from 'axios'
import { STORAGE_KEYS } from '../config/env'
import { API_CONFIG, AUTH_ENDPOINTS } from '../config/env'

let isRefreshing = false
let refreshPromise: Promise<string | null> | null = null

const refreshAccessToken = async (): Promise<string | null> => {
  const refreshToken = localStorage.getItem(STORAGE_KEYS.REFRESH_TOKEN)
  if (!refreshToken) return null

  if (isRefreshing && refreshPromise) {
    return refreshPromise
  }

  isRefreshing = true
  refreshPromise = axios
    .post(`${API_CONFIG.SSO}${AUTH_ENDPOINTS.REFRESH}`, { refreshToken }, {
      headers: { 'Content-Type': 'application/json' },
    })
    .then((res) => {
      const nextAccessToken = res?.data?.token?.accessToken as string | undefined
      const nextRefreshToken = res?.data?.token?.refreshToken as string | undefined

      if (!nextAccessToken) return null

      localStorage.setItem(STORAGE_KEYS.ACCESS_TOKEN, nextAccessToken)
      if (nextRefreshToken) {
        localStorage.setItem(STORAGE_KEYS.REFRESH_TOKEN, nextRefreshToken)
      }

      return nextAccessToken
    })
    .catch(() => null)
    .finally(() => {
      isRefreshing = false
      refreshPromise = null
    })

  return refreshPromise
}

const hardLogout = () => {
  localStorage.removeItem(STORAGE_KEYS.ACCESS_TOKEN)
  localStorage.removeItem(STORAGE_KEYS.REFRESH_TOKEN)
  localStorage.removeItem(STORAGE_KEYS.USER)
  window.location.href = '/login'
}

export const createHttpClient = (baseURL: string): AxiosInstance => {
  const client = axios.create({
    baseURL,
    headers: {
      'Content-Type': 'application/json',
    },
  })

  // Request interceptor - dodaj token
  client.interceptors.request.use(
    (config) => {
      const token = localStorage.getItem(STORAGE_KEYS.ACCESS_TOKEN)
      if (token) {
        config.headers.Authorization = `Bearer ${token}`
      }
      return config
    },
    (error) => Promise.reject(error)
  )

  // Response interceptor - obrada grešaka
  client.interceptors.response.use(
    (response) => response,
    async (error) => {
      if (error.response?.status !== 401) {
        return Promise.reject(error)
      }

      const originalRequest = error.config || {}
      if (originalRequest._retry) {
        hardLogout()
        return Promise.reject(error)
      }

      originalRequest._retry = true
      const nextToken = await refreshAccessToken()
      if (!nextToken) {
        hardLogout()
        return Promise.reject(error)
      }

      originalRequest.headers = originalRequest.headers || {}
      originalRequest.headers.Authorization = `Bearer ${nextToken}`

      return client(originalRequest)
    }
  )

  return client
}
