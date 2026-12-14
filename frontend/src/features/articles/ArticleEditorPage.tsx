import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { createArticle, getArticle, updateArticle } from '../../api/articles'
import { listCategories } from '../../api/cases'
import { Spinner, ErrorState, Card } from '../../components/ui/Feedback'
import { Reveal } from '../../components/ui/Reveal'
import { Input, Select, Textarea } from '../../components/ui/Field'
import { Button } from '../../components/ui/Button'
import { ApiRequestError } from '../../api/client'
import { useAuthStore } from '../../store/authStore'

export function ArticleEditorPage() {
    const { id } = useParams<{ id: string }>()
    const isEditing = Boolean(id)
    const navigate = useNavigate()
    const queryClient = useQueryClient()
    const role = useAuthStore((s) => s.user?.role)
    const basePath = role === 'lawyer' ? '/lawyer' : role === 'admin' ? '/admin' : '/client'

    const { data: categories } = useQuery({ queryKey: ['categories'], queryFn: listCategories })
    const existing = useQuery({
        queryKey: ['article', id],
        queryFn: () => getArticle(id as string),
        enabled: isEditing,
    })

    const [title, setTitle] = useState('')
    const [categoryId, setCategoryId] = useState('')
    const [summary, setSummary] = useState('')
    const [body, setBody] = useState('')
    const [source, setSource] = useState('')

    useEffect(() => {
        if (existing.data) {
            setTitle(existing.data.title)
            setCategoryId(existing.data.category_id ?? '')
            setSummary(existing.data.summary)
            setBody(existing.data.body)
            setSource(existing.data.source)
        }
    }, [existing.data])

    const save = useMutation({
        mutationFn: () => {
            const payload = { title, category_id: categoryId || null, summary, body, source }
            return isEditing ? updateArticle(id as string, payload) : createArticle(payload)
        },
        onSuccess: (article) => {
            queryClient.invalidateQueries({ queryKey: ['articles'] })
            queryClient.invalidateQueries({ queryKey: ['article', article.id] })
            navigate(`${basePath}/articles/${article.id}`)
        },
    })

    if (isEditing && existing.isLoading) return <Spinner label="Загружаем статью…" />
    if (isEditing && existing.isError) {
        return <ErrorState message={(existing.error as ApiRequestError).message} onRetry={existing.refetch} />
    }

    return (
        <div className="space-y-6">
            <div>
                <h1 className="text-2xl font-bold text-white">{isEditing ? 'Редактировать статью' : 'Новая статья'}</h1>
                <p className="text-sm text-slate-400">Статья появится в общей базе знаний, доступной всем пользователям.</p>
            </div>

            <Reveal>
                <Card className="space-y-4 p-6">
                    <Input label="Заголовок" value={title} onChange={(e) => setTitle(e.target.value)} />
                    <Select label="Категория" value={categoryId} onChange={(e) => setCategoryId(e.target.value)}>
                        <option value="">Без категории</option>
                        {categories?.map((cat) => (
                            <option key={cat.id} value={cat.id}>
                                {cat.name_ru}
                            </option>
                        ))}
                    </Select>
                    <Textarea
                        label="Краткое описание"
                        value={summary}
                        onChange={(e) => setSummary(e.target.value)}
                        rows={2}
                        placeholder="Коротко, что внутри статьи - видно в списке и поиске"
                    />
                    <Textarea label="Текст статьи" value={body} onChange={(e) => setBody(e.target.value)} rows={14} />
                    <Input
                        label="Источник"
                        value={source}
                        onChange={(e) => setSource(e.target.value)}
                        placeholder="Например: Трудовой кодекс РК, ст. 56"
                    />
                    <p className="-mt-2 text-xs text-slate-500">
                        Укажите закон и, по возможности, номер статьи, на которых основана статья, чтобы читатель мог проверить
                        информацию сам.
                    </p>

                    {save.isError && <ErrorState message={(save.error as ApiRequestError).message} />}

                    <div className="flex gap-2 pt-2">
                        <Button
                            loading={save.isPending}
                            disabled={!title.trim() || !body.trim()}
                            onClick={() => save.mutate()}
                        >
                            {isEditing ? 'Сохранить' : 'Опубликовать'}
                        </Button>
                        <Button variant="secondary" onClick={() => navigate(-1)}>
                            Отмена
                        </Button>
                    </div>
                </Card>
            </Reveal>
        </div>
    )
}