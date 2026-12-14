import axios, { AxiosError, type InternalAxiosRequestConfig } from 'axios'
import { useAuthStore } from '../store/authStore'
import type { ApiError, TokenPair } from './types'

export const API_BASE_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080/api/v1'

export const apiClient = axios.create({ baseURL: API_BASE_URL })

apiClient.interceptors.request.use((config) => {
  const token = useAuthStore.getState().accessToken
  if (token) {
    config.headers.set('Authorization', `Bearer ${token}`)
  }
  return config
})

export class ApiRequestError extends Error {
  code: string
  fields?: Record<string, string>
  status?: number

  constructor(message: string, code: string, status?: number, fields?: Record<string, string>) {
    super(message)
    this.code = code
    this.status = status
    this.fields = fields
  }
}

function toApiError(error: AxiosError<{ error?: ApiError }>): ApiRequestError {
  if (error.response?.data?.error) {
    const { code, message, fields } = error.response.data.error
    return new ApiRequestError(message, code, error.response.status, fields)
  }
  if (error.response) {
    return new ApiRequestError('Unexpected server error', 'unknown', error.response.status)
  }
  return new ApiRequestError('Network error - the server is unreachable', 'network_error')
}

let refreshInFlight: Promise<string | null> | null = null

async function refreshAccessToken(): Promise<string | null> {
  const { refreshToken, setTokens, clear } = useAuthStore.getState()
  if (!refreshToken) return null

  try {
    const res = await axios.post<{ data: { tokens: TokenPair } }>(
      `${API_BASE_URL}/auth/refresh`,
      { refresh_token: refreshToken },
    )
    const tokens = res.data.data.tokens
    setTokens(tokens)
    return tokens.access_token
  } catch {
    clear()
    return null
  }
}

apiClient.interceptors.response.use(
  (response) => response,
  async (error: AxiosError<{ error?: ApiError }>) => {
    const original = error.config as (InternalAxiosRequestConfig & { _retried?: boolean }) | undefined

    if (error.response?.status === 401 && original && !original._retried) {
      original._retried = true
      refreshInFlight ??= refreshAccessToken().finally(() => {
        refreshInFlight = null
      })
      const newToken = await refreshInFlight
      if (newToken) {
        original.headers.set('Authorization', `Bearer ${newToken}`)
        return apiClient.request(original)
      }
    }

    return Promise.reject(toApiError(error))
  },
)
