import { apiClient } from './client'
import type { CaseDocument } from './types'

export async function listDocuments(caseId: string) {
  const res = await apiClient.get<{ data: CaseDocument[] }>(`/cases/${caseId}/documents`)
  return res.data.data ?? []
}

export async function uploadDocument(caseId: string, file: File) {
  const form = new FormData()
  form.append('file', file)
  const res = await apiClient.post<{ data: CaseDocument }>(`/cases/${caseId}/documents`, form, {
    headers: { 'Content-Type': 'multipart/form-data' },
  })
  return res.data.data
}

export async function downloadDocument(docId: string, fileName: string) {
  const res = await apiClient.get(`/documents/${docId}/download`, { responseType: 'blob' })
  const url = URL.createObjectURL(res.data as Blob)
  const link = document.createElement('a')
  link.href = url
  link.download = fileName
  link.click()
  URL.revokeObjectURL(url)
}

export async function deleteDocument(docId: string) {
  await apiClient.delete(`/documents/${docId}`)
}
