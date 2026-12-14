import { apiClient } from './client'
import type { CaseMessage, MessageInboxItem, PaginationMeta } from './types'

export async function listMessages(caseId: string) {
  const res = await apiClient.get<{ data: CaseMessage[]; meta: PaginationMeta }>(`/cases/${caseId}/messages`)
  return res.data.data ?? []
}

export async function sendMessage(caseId: string, body: string) {
  const res = await apiClient.post<{ data: CaseMessage }>(`/cases/${caseId}/messages`, { body })
  return res.data.data
}

export async function getUnreadCount() {
  const res = await apiClient.get<{ data: { unread_count: number } }>('/messages/unread-count')
  return res.data.data.unread_count
}

export async function getUnreadCountForCase(caseId: string) {
  const res = await apiClient.get<{ data: { unread_count: number } }>(`/cases/${caseId}/messages/unread-count`)
  return res.data.data.unread_count
}

export async function getMessagesInbox() {
  const res = await apiClient.get<{ data: MessageInboxItem[] }>('/messages/inbox')
  return res.data.data ?? []
}