/**
 * Application Configuration
 */

const SSO_API = import.meta.env.VITE_SSO_API || 'http://localhost:8001'
const MUP_API = import.meta.env.VITE_MUP_API || 'http://localhost:8002'
const ZZS_API = import.meta.env.VITE_ZZS_API || 'http://localhost:8003'

export const API_CONFIG = {
  SSO: SSO_API,
  MUP: MUP_API,
  ZZS: ZZS_API,
}

// Auth endpoints
export const AUTH_ENDPOINTS = {
  LOGIN: '/auth/login',
  REGISTER: '/auth/register',
  LOGOUT: '/auth/logout',
  REFRESH: '/auth/refresh',
  ME: '/auth/me',
}

// Storage keys
export const STORAGE_KEYS = {
  ACCESS_TOKEN: 'access_token',
  REFRESH_TOKEN: 'refresh_token',
  USER: 'user',
  CURRENT_SERVICE: 'current_service',
}

// Service types
export type Service = 'MUP' | 'ZZS'
