import { beforeEach, describe, expect, it } from 'vitest'
import type { TokenPair, User } from '../api/types'
import { useAuthStore } from './authStore'

const user: User = {
  id: 'u-1',
  email: 'client@qamqor.test',
  full_name: 'Test Client',
  role: 'client',
  is_active: true,
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
}

const tokens: TokenPair = {
  access_token: 'access-123',
  refresh_token: 'refresh-456',
  expires_in: 900,
  token_type: 'Bearer',
}

beforeEach(() => {
  useAuthStore.setState({ user: null, accessToken: null, refreshToken: null })
})

describe('useAuthStore', () => {
  it('starts with no session', () => {
    const state = useAuthStore.getState()
    expect(state.user).toBeNull()
    expect(state.accessToken).toBeNull()
    expect(state.refreshToken).toBeNull()
  })

  it('setSession stores the user and both tokens', () => {
    useAuthStore.getState().setSession(user, tokens)
    const state = useAuthStore.getState()
    expect(state.user).toEqual(user)
    expect(state.accessToken).toBe('access-123')
    expect(state.refreshToken).toBe('refresh-456')
  })

  it('setTokens updates only the tokens, leaving the user untouched', () => {
    useAuthStore.getState().setSession(user, tokens)
    useAuthStore.getState().setTokens({ ...tokens, access_token: 'access-789' })
    const state = useAuthStore.getState()
    expect(state.accessToken).toBe('access-789')
    expect(state.user).toEqual(user)
  })

  it('setUser updates only the user, leaving tokens untouched', () => {
    useAuthStore.getState().setSession(user, tokens)
    const updated = { ...user, full_name: 'Renamed Client' }
    useAuthStore.getState().setUser(updated)
    const state = useAuthStore.getState()
    expect(state.user?.full_name).toBe('Renamed Client')
    expect(state.accessToken).toBe('access-123')
  })

  it('clear wipes the whole session (logout)', () => {
    useAuthStore.getState().setSession(user, tokens)
    useAuthStore.getState().clear()
    const state = useAuthStore.getState()
    expect(state.user).toBeNull()
    expect(state.accessToken).toBeNull()
    expect(state.refreshToken).toBeNull()
  })
})
