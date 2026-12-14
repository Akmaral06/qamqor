import { apiClient } from './client'
import type { PaginationMeta, SystemStats, User, UserRole } from './types'

export interface ListUsersParams {
  page?: number
  page_size?: number
  role?: UserRole
  search?: string
}

export async function listUsers(params: ListUsersParams) {
  const res = await apiClient.get<{ data: User[]; meta: PaginationMeta }>('/admin/users', { params })
  return { ...res.data, data: res.data.data ?? [] }
}

export async function setUserActive(id: string, active: boolean) {
  await apiClient.patch(`/admin/users/${id}/active`, { active })
}

export async function setUserRole(id: string, role: UserRole) {
  await apiClient.patch(`/admin/users/${id}/role`, { role })
}

export async function fetchStats() {
  const res = await apiClient.get<{ data: SystemStats }>('/admin/stats')
  return res.data.data
}
