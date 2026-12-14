

export type UserRole = 'client' | 'lawyer' | 'admin'

export interface User {
  id: string
  email: string
  full_name: string
  role: UserRole
  phone?: string | null
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface TokenPair {
  access_token: string
  refresh_token: string
  expires_in: number
  token_type: string
}

export type CaseStatus =
    | 'draft'
    | 'submitted'
    | 'in_review'
    | 'assigned'
    | 'in_progress'
    | 'resolved'
    | 'closed'

export interface LegalCategory {
  id: string
  code: string
  name_ru: string
  name_en: string
  description: string
}

export interface CaseWithRelations {
  id: string
  client_id: string
  lawyer_id?: string | null
  category_id?: string | null
  title: string
  category: string
  description: string
  summary: string
  status: CaseStatus
  consent_given_at?: string | null
  submitted_at?: string | null
  created_at: string
  updated_at: string
  client_name: string
  lawyer_name?: string | null
  doc_count: number
  open_gaps: number
}

export type EventSource = 'client' | 'ai' | 'lawyer' | 'system'

export interface CaseEvent {
  id: string
  case_id: string
  event_date: string
  title: string
  description: string
  source: EventSource
  created_at: string
}

export type DocumentStatus = 'new' | 'processing' | 'analyzed' | 'error'

export interface CaseDocument {
  id: string
  case_id: string
  uploaded_by: string
  file_name: string
  mime_type: string
  size_bytes: number
  status: DocumentStatus
  ai_notes: string
  created_at: string
}

export interface CaseMessage {
  id: string
  case_id: string
  sender_id: string
  body: string
  created_at: string
}

export interface MessageInboxItem {
  case_id: string
  case_title: string
  counterpart_name: string
  last_message: string
  last_message_at: string
  last_sender_id: string
  unread_count: number
}

export type TaskStatus = 'open' | 'in_progress' | 'done'

export interface CaseTask {
  id: string
  case_id: string
  created_by: string
  title: string
  description: string
  status: TaskStatus
  due_date?: string | null
  created_at: string
  updated_at: string
}

export type IntakeRole = 'ai' | 'client'

export interface AIIntakeMessage {
  id?: string
  case_id?: string
  role: IntakeRole
  body: string
  step_order: number
  created_at?: string
}

export interface IntakeState {
  messages: AIIntakeMessage[]
  done: boolean
}

export interface CaseGap {
  id: string
  case_id: string
  description: string
  resolved: boolean
  created_at: string
}

export interface PaginationMeta {
  page: number
  page_size: number
  total_items: number
  total_pages: number
}

export interface ApiError {
  code: string
  message: string
  fields?: Record<string, string>
}

export interface Article {
  id: string
  title: string
  category_id?: string | null
  summary: string
  body: string
  source: string
  author_id?: string | null
  created_at: string
  updated_at: string
}

export interface ArticleWithRelations extends Article {
  category_name?: string
  author_name?: string | null
}

export interface SystemStats {
  total_clients: number
  total_lawyers: number
  total_admins: number
  cases: Record<CaseStatus, number>
}