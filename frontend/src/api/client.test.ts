import axios from 'axios'
import MockAdapter from 'axios-mock-adapter'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { useAuthStore } from '../store/authStore'
import { apiClient, ApiRequestError } from './client'

let apiMock: MockAdapter
let globalMock: MockAdapter

beforeEach(() => {
  apiMock = new MockAdapter(apiClient)
  globalMock = new MockAdapter(axios)
  useAuthStore.setState({ user: null, accessToken: null, refreshToken: null })
})

afterEach(() => {
  apiMock.restore()
  globalMock.restore()
})

describe('apiClient request interceptor', () => {
  it('attaches the Authorization header when an access token is present', async () => {
    useAuthStore.setState({ accessToken: 'token-abc' })
    apiMock.onGet('/me').reply((config) => {
      expect(config.headers?.Authorization).toBe('Bearer token-abc')
      return [200, { data: { id: 'u1' } }]
    })

    const res = await apiClient.get('/me')
    expect(res.data.data.id).toBe('u1')
  })

  it('sends no Authorization header when logged out', async () => {
    apiMock.onGet('/categories').reply((config) => {
      expect(config.headers?.Authorization).toBeUndefined()
      return [200, { data: [] }]
    })
    await apiClient.get('/categories')
  })
})

describe('apiClient response interceptor - error normalisation', () => {
  it('turns a backend validation error into an ApiRequestError with fields', async () => {
    apiMock.onPost('/cases').reply(422, {
      error: { code: 'validation_error', message: 'One or more fields failed validation', fields: { title: 'is required' } },
    })

    await expect(apiClient.post('/cases', {})).rejects.toMatchObject({
      message: 'One or more fields failed validation',
      code: 'validation_error',
      status: 422,
      fields: { title: 'is required' },
    })
  })

  it('reports a network error distinctly from a server error', async () => {
    apiMock.onGet('/categories').networkError()

    let caught: unknown
    try {
      await apiClient.get('/categories')
    } catch (err) {
      caught = err
    }
    expect(caught).toBeInstanceOf(ApiRequestError)
    expect((caught as ApiRequestError).code).toBe('network_error')
  })
})

describe('apiClient response interceptor - silent token refresh', () => {
  it('refreshes an expired access token once and retries the original request', async () => {
    useAuthStore.setState({ accessToken: 'expired-token', refreshToken: 'refresh-token' })

    let meAttempts = 0
    apiMock.onGet('/me').reply((config) => {
      meAttempts += 1
      if (config.headers?.Authorization === 'Bearer expired-token') {
        return [401, { error: { code: 'unauthorized', message: 'Authentication is required' } }]
      }
      if (config.headers?.Authorization === 'Bearer new-token') {
        return [200, { data: { id: 'u1' } }]
      }
      return [401, { error: { code: 'unauthorized', message: 'unexpected' } }]
    })

    globalMock.onPost(/\/auth\/refresh$/).reply(200, {
      data: { tokens: { access_token: 'new-token', refresh_token: 'new-refresh', expires_in: 900, token_type: 'Bearer' } },
    })

    const res = await apiClient.get('/me')

    expect(res.data.data.id).toBe('u1')
    expect(meAttempts).toBe(2)
    expect(useAuthStore.getState().accessToken).toBe('new-token')
  })

  it('clears the session and surfaces an error when the refresh token is itself invalid', async () => {
    useAuthStore.setState({ accessToken: 'expired-token', refreshToken: 'bad-refresh-token' })

    apiMock.onGet('/me').reply(401, { error: { code: 'unauthorized', message: 'Authentication is required' } })
    globalMock.onPost(/\/auth\/refresh$/).reply(401, { error: { code: 'unauthorized', message: 'invalid refresh token' } })

    await expect(apiClient.get('/me')).rejects.toBeInstanceOf(ApiRequestError)

    const state = useAuthStore.getState()
    expect(state.accessToken).toBeNull()
    expect(state.refreshToken).toBeNull()
  })
})
