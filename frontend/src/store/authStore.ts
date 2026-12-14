import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { TokenPair, User } from '../api/types'

interface AuthState {
  user: User | null
  accessToken: string | null
  refreshToken: string | null
  setSession: (user: User, tokens: TokenPair) => void
  setTokens: (tokens: TokenPair) => void
  setUser: (user: User) => void
  clear: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      user: null,
      accessToken: null,
      refreshToken: null,
      setSession: (user, tokens) =>
        set({ user, accessToken: tokens.access_token, refreshToken: tokens.refresh_token }),
      setTokens: (tokens) =>
        set({ accessToken: tokens.access_token, refreshToken: tokens.refresh_token }),
      setUser: (user) => set({ user }),
      clear: () => set({ user: null, accessToken: null, refreshToken: null }),
    }),
    { name: 'qamqor-auth' },
  ),
)
