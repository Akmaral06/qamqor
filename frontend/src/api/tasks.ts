import { apiClient } from './client'
import type { CaseTask, TaskStatus } from './types'

export async function listTasks(caseId: string) {
  const res = await apiClient.get<{ data: CaseTask[] }>(`/cases/${caseId}/tasks`)
  return res.data.data ?? []
}

export async function createTask(caseId: string, payload: { title: string; description?: string; due_date?: string }) {
  const res = await apiClient.post<{ data: CaseTask }>(`/cases/${caseId}/tasks`, payload)
  return res.data.data
}

export async function setTaskStatus(taskId: string, status: TaskStatus) {
  await apiClient.patch(`/tasks/${taskId}/status`, { status })
}

export async function deleteTask(taskId: string) {
  await apiClient.delete(`/tasks/${taskId}`)
}
