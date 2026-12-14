import { apiClient } from './client'
import type { ArticleWithRelations, PaginationMeta } from './types'

export interface ListArticlesParams {
    page?: number
    page_size?: number
    search?: string
    category_id?: string
}

export async function listArticles(params: ListArticlesParams) {
    const res = await apiClient.get<{ data: ArticleWithRelations[]; meta: PaginationMeta }>('/articles', { params })
    return { ...res.data, data: res.data.data ?? [] }
}

export async function getArticle(id: string) {
    const res = await apiClient.get<{ data: ArticleWithRelations }>(`/articles/${id}`)
    return res.data.data
}

export interface ArticleInput {
    title: string
    category_id?: string | null
    summary: string
    body: string
    source: string
}

export async function createArticle(payload: ArticleInput) {
    const res = await apiClient.post<{ data: ArticleWithRelations }>('/admin/articles', payload)
    return res.data.data
}

export async function updateArticle(id: string, payload: ArticleInput) {
    const res = await apiClient.patch<{ data: ArticleWithRelations }>(`/admin/articles/${id}`, payload)
    return res.data.data
}

export async function deleteArticle(id: string) {
    await apiClient.delete(`/admin/articles/${id}`)
}