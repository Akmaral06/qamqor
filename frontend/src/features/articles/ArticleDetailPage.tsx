import { useNavigate, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { getArticle, deleteArticle } from '../../api/articles'
import { Spinner, ErrorState, Card } from '../../components/ui/Feedback'
import { Reveal } from '../../components/ui/Reveal'
import { Button } from '../../components/ui/Button'
import { ApiRequestError } from '../../api/client'
import { useAuthStore } from '../../store/authStore'

export function ArticleDetailPage() {
    const { id } = useParams<{ id: string }>()
    const navigate = useNavigate()
    const queryClient = useQueryClient()
    const role = useAuthStore((s) => s.user?.role)
    const isAdmin = role === 'admin'
    const basePath = role === 'lawyer' ? '/lawyer' : role === 'admin' ? '/admin' : '/client'

    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['article', id],
        queryFn: () => getArticle(id as string),
        enabled: Boolean(id),
    })

    const removeArticle = useMutation({
        mutationFn: () => deleteArticle(id as string),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['articles'] })
            navigate(`${basePath}/articles`)
        },
    })

    if (isLoading) return <Spinner label="Загружаем статью…" />
    if (isError) return <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />
    if (!data) return null

    return (
        <div className="space-y-6">
            <Button variant="ghost" onClick={() => navigate(`${basePath}/articles`)}>
                ← Ко всем статьям
            </Button>

            <Reveal>
                <Card accent="accent" className="p-6 sm:p-8">
                    <div className="flex flex-wrap items-center gap-2">
                        {data.category_name && (
                            <span className="rounded-lg border border-slate-600 bg-slate-800 px-2 py-0.5 text-[11px] font-medium uppercase tracking-wide text-slate-400">
              {data.category_name}
            </span>
                        )}
                        <span className="text-xs text-slate-500">
            Обновлено {new Date(data.updated_at).toLocaleDateString('ru-RU')}
                            {data.author_name ? ` · ${data.author_name}` : ''}
          </span>
                    </div>
                    <h1 className="mt-3 text-2xl font-bold text-white">{data.title}</h1>
                    {data.summary && <p className="mt-3 text-sm text-slate-400">{data.summary}</p>}
                    <div className="mt-6 whitespace-pre-wrap text-sm leading-relaxed text-slate-200">{data.body}</div>

                    {data.source && (
                        <p className="mt-6 border-t border-slate-800 pt-4 text-xs text-slate-500">
                            <span className="font-semibold uppercase tracking-wide text-slate-400">Источник: </span>
                            {data.source}
                        </p>
                    )}

                    {isAdmin && (
                        <div className="mt-8 flex gap-2 border-t border-slate-800 pt-4">
                            <Button variant="secondary" onClick={() => navigate(`${basePath}/articles/${data.id}/edit`)}>
                                Изменить
                            </Button>
                            <Button
                                variant="danger"
                                loading={removeArticle.isPending}
                                onClick={() => {
                                    if (confirm(`Удалить статью «${data.title}»?`)) removeArticle.mutate()
                                }}
                            >
                                Удалить
                            </Button>
                        </div>
                    )}
                </Card>
            </Reveal>
        </div>
    )
}