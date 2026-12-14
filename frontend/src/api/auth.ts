import { apiClient } from './client'
import type { TokenPair, User, UserRole } from './types'

interface AuthResponse {
  user: User
  tokens: TokenPair
}

export async function login(email: string, password: string) {
  const res = await apiClient.post<{ data: AuthResponse }>('/auth/login', { email, password })
  return res.data.data
}

export interface RegisterPayload {
  email: string
  password: string
  full_name: string
  role: Extract<UserRole, 'client' | 'lawyer'>
  phone?: string
}

export async function register(payload: RegisterPayload) {
  const res = await apiClient.post<{ data: AuthResponse }>('/auth/register', payload)
  return res.data.data
}

export async function logout(refreshToken: string) {
  await apiClient.post('/auth/logout', { refresh_token: refreshToken })
}

export async function fetchMe() {
  const res = await apiClient.get<{ data: User }>('/me')
  return res.data.data
}
