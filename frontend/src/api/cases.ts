import { apiClient } from './client'
import type {
  CaseEvent,
  CaseGap,
  CaseStatus,
  CaseWithRelations,
  IntakeState,
  LegalCategory,
  PaginationMeta,
} from './types'

export interface ListCasesParams {
  page?: number
  page_size?: number
  sort?: string
  search?: string
  status?: CaseStatus
  category?: string
  pool?: boolean
}

export async function listCases(params: ListCasesParams) {
  const res = await apiClient.get<{ data: CaseWithRelations[]; meta: PaginationMeta }>('/cases', { params })

  return { ...res.data, data: res.data.data ?? [] }
}

export async function getCase(id: string) {
  const res = await apiClient.get<{ data: CaseWithRelations }>(`/cases/${id}`)
  return res.data.data
}

export async function createCase(payload: { title: string; description: string }) {
  const res = await apiClient.post<{ data: CaseWithRelations }>('/cases', payload)
  return res.data.data
}

export async function deleteCase(id: string) {
  await apiClient.delete(`/cases/${id}`)
}

export async function setCaseStatus(id: string, status: CaseStatus) {
  await apiClient.patch(`/cases/${id}/status`, { status })
}

export async function submitCase(id: string, lawyerId?: string) {
  await apiClient.post(`/cases/${id}/submit`, lawyerId ? { lawyer_id: lawyerId } : {})
}

export async function claimCase(id: string) {
  await apiClient.post(`/cases/${id}/claim`)
}

export async function getIntake(caseId: string) {
  const res = await apiClient.get<{ data: IntakeState }>(`/cases/${caseId}/intake`)
  return res.data.data
}

export async function answerIntake(caseId: string, answer: string) {
  const res = await apiClient.post<{ data: IntakeState }>(`/cases/${caseId}/intake/answer`, { answer })
  return res.data.data
}

export async function getTimeline(caseId: string) {
  const res = await apiClient.get<{ data: CaseEvent[] }>(`/cases/${caseId}/timeline`)
  return res.data.data ?? []
}

export async function getGaps(caseId: string) {
  const res = await apiClient.get<{ data: CaseGap[] }>(`/cases/${caseId}/gaps`)
  return res.data.data ?? []
}

export async function listCategories() {
  const res = await apiClient.get<{ data: LegalCategory[] }>('/categories')
  return res.data.data ?? []
}
