import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import * as authApi from '../api/auth'
import { useAuthStore } from '../store/authStore'

export function useAuth() {
  const { user, accessToken, refreshToken, setSession, clear } = useAuthStore()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const loginMutation = useMutation({
    mutationFn: ({ email, password }: { email: string; password: string }) => authApi.login(email, password),
    onSuccess: ({ user, tokens }) => {
      setSession(user, tokens)
      navigate(homeFor(user.role))
    },
  })

  const registerMutation = useMutation({
    mutationFn: authApi.register,
    onSuccess: ({ user, tokens }) => {
      setSession(user, tokens)
      navigate(homeFor(user.role))
    },
  })

  async function logout() {
    if (refreshToken) {
      try {
        await authApi.logout(refreshToken)
      } catch {

      }
    }
    clear()
    queryClient.clear()
    navigate('/login')
  }

  return {
    user,
    isAuthenticated: Boolean(accessToken && user),
    login: loginMutation,
    register: registerMutation,
    logout,
  }
}

export function homeFor(role: string) {
  switch (role) {
    case 'lawyer':
      return '/lawyer'
    case 'admin':
      return '/admin'
    default:
      return '/client'
  }
}
