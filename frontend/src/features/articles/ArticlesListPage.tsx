import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { listArticles, deleteArticle } from '../../api/articles'
import { listCategories } from '../../api/cases'
import { Spinner, ErrorState, EmptyState, Card } from '../../components/ui/Feedback'
import { Pagination } from '../../components/ui/Pagination'
import { Input, Select } from '../../components/ui/Field'
import { Button } from '../../components/ui/Button'
import { PageBanner } from '../../components/layout/PageBanner'
import { Reveal } from '../../components/ui/Reveal'
import { DocumentIcon, BookIcon } from '../../components/ui/icons'
import { ApiRequestError } from '../../api/client'
import { useAuthStore } from '../../store/authStore'

const PAGE_SIZE = 10

export function ArticlesListPage() {
    const navigate = useNavigate()
    const queryClient = useQueryClient()
    const role = useAuthStore((s) => s.user?.role)
    const isAdmin = role === 'admin'
    const basePath = role === 'lawyer' ? '/lawyer' : role === 'admin' ? '/admin' : '/client'

    const [page, setPage] = useState(1)
    const [search, setSearch] = useState('')
    const [categoryId, setCategoryId] = useState('')

    const { data: categories } = useQuery({ queryKey: ['categories'], queryFn: listCategories })

    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['articles', { page, search, categoryId }],
        queryFn: () =>
            listArticles({ page, page_size: PAGE_SIZE, search: search || undefined, category_id: categoryId || undefined }),
    })

    const removeArticle = useMutation({
        mutationFn: deleteArticle,
        onSuccess: () => queryClient.invalidateQueries({ queryKey: ['articles'] }),
    })

    return (
        <div className="space-y-6">
            <PageBanner
                icon={DocumentIcon}
                eyebrow="База знаний"
                title="Статьи"
                subtitle="Юридические статьи и разборы ситуаций - ищите по теме или смотрите по категориям."
                image="https://images.unsplash.com/photo-1505664194779-8beaceb93744?fm=jpg&q=70&w=1400&auto=format&fit=crop"
                action={isAdmin ? <Button onClick={() => navigate(`${basePath}/articles/new`)}>Добавить статью</Button> : undefined}
            />

            <div className="flex flex-wrap gap-3">
                <Input
                    placeholder="Поиск по статьям…"
                    value={search}
                    onChange={(e) => {
                        setSearch(e.target.value)
                        setPage(1)
                    }}
                    className="w-72"
                />
                <Select
                    value={categoryId}
                    onChange={(e) => {
                        setCategoryId(e.target.value)
                        setPage(1)
                    }}
                    className="w-64"
                >
                    <option value="">Все категории</option>
                    {categories?.map((cat) => (
                        <option key={cat.id} value={cat.id}>
                            {cat.name_ru}
                        </option>
                    ))}
                </Select>
            </div>

            {isLoading && <Spinner label="Загружаем статьи…" />}
            {isError && <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />}
            {data && data.data.length === 0 && (
                <EmptyState title="Статьи не найдены" hint="Попробуйте изменить запрос или выбрать другую категорию." />
            )}

            {data && data.data.length > 0 && (
                <>
                    <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                        {data.data.map((article, i) => (
                            <Reveal key={article.id} delay={(i % 6) * 70}>
                                <Card hover className="group flex h-full flex-col gap-3 p-5">
                                    <button
                                        onClick={() => navigate(`${basePath}/articles/${article.id}`)}
                                        className="flex min-w-0 flex-1 flex-col gap-3 text-left"
                                    >
                    <span className="flex h-10 w-10 shrink-0 items-center justify-center border border-slate-700 text-accent-500 transition-colors duration-300 group-hover:border-accent-600">
                      <BookIcon className="h-5 w-5" />
                    </span>
                                        <div>
                                            <div className="flex flex-wrap items-center gap-2">
                                                {article.category_name && (
                                                    <span className="rounded-lg border border-slate-600 bg-slate-800 px-2 py-0.5 text-[11px] font-medium uppercase tracking-wide text-slate-400">
                            {article.category_name}
                          </span>
                                                )}
                                                <span className="text-xs text-slate-500">
                          {new Date(article.updated_at).toLocaleDateString('ru-RU')}
                        </span>
                                            </div>
                                            <p className="mt-2 text-base font-semibold text-white group-hover:text-white">{article.title}</p>
                                            {article.summary && <p className="mt-1 line-clamp-3 text-sm text-slate-400">{article.summary}</p>}
                                        </div>
                                    </button>
                                    {isAdmin && (
                                        <div className="flex shrink-0 gap-2 border-t border-slate-800 pt-3">
                                            <Button variant="secondary" onClick={() => navigate(`${basePath}/articles/${article.id}/edit`)}>
                                                Изменить
                                            </Button>
                                            <Button
                                                variant="danger"
                                                loading={removeArticle.isPending && removeArticle.variables === article.id}
                                                onClick={() => {
                                                    if (confirm(`Удалить статью «${article.title}»?`)) removeArticle.mutate(article.id)
                                                }}
                                            >
                                                Удалить
                                            </Button>
                                        </div>
                                    )}
                                </Card>
                            </Reveal>
                        ))}
                    </div>
                    <Card className="p-2">
                        <Pagination meta={data.meta} onPageChange={setPage} />
                    </Card>
                </>
            )}
        </div>
    )
}