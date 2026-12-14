import { useEffect, useRef, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { answerIntake, getIntake } from '../../api/cases'
import { Spinner, ErrorState, Card } from '../../components/ui/Feedback'
import { Button } from '../../components/ui/Button'
import { Textarea } from '../../components/ui/Field'
import { ApiRequestError } from '../../api/client'
import { CheckCircleIcon } from '../../components/ui/icons'

const ADVICE_PREFIX = 'Совет ИИ:'

export function IntakeChat({ caseId }: { caseId: string }) {
    const queryClient = useQueryClient()
    const [answer, setAnswer] = useState('')
    const bottomRef = useRef<HTMLDivElement>(null)

    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['intake', caseId],
        queryFn: () => getIntake(caseId),
    })

    const submit = useMutation({
        mutationFn: () => answerIntake(caseId, answer),
        onSuccess: () => {
            setAnswer('')
            queryClient.invalidateQueries({ queryKey: ['intake', caseId] })
            queryClient.invalidateQueries({ queryKey: ['timeline', caseId] })
            queryClient.invalidateQueries({ queryKey: ['gaps', caseId] })
            queryClient.invalidateQueries({ queryKey: ['case', caseId] })
        },
    })

    // Keep the latest message AND the reply form in view - without this, once
    // the dialogue grows past one screen the person has to scroll down
    // themselves every time, and scrolling only to the last message left the
    // input field hidden below the fold. The marker this scrolls to sits at
    // the very end of the component (after the form), so bringing it into
    // view naturally reveals the form sitting just above it too.
    useEffect(() => {
        bottomRef.current?.scrollIntoView({ block: 'end' })
    }, [data?.messages.length, data?.done])

    if (isLoading) return <Spinner label="Загружаем диалог…" />
    if (isError) return <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />
    if (!data) return null

    return (
        <div className="space-y-4">
            <div className="space-y-3">
                {data.messages.map((m, i) =>
                        m.role === 'ai' && m.body.startsWith(ADVICE_PREFIX) ? (
                            <Card key={i} accent="emerald" className="flex gap-3 p-4">
              <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-emerald-700 text-white">
                <CheckCircleIcon className="h-4.5 w-4.5" />
              </span>
                                <div className="min-w-0">
                                    <p className="text-xs font-semibold uppercase tracking-wide text-emerald-300">Рекомендация ИИ</p>
                                    <p className="mt-1 text-sm text-emerald-100">{m.body.slice(ADVICE_PREFIX.length).trim()}</p>
                                </div>
                            </Card>
                        ) : (
                            <div key={i} className={`flex ${m.role === 'client' ? 'justify-end' : 'justify-start'}`}>
                                <div
                                    className={`max-w-[80%] rounded-lg border px-4 py-2 text-sm ${
                                        m.role === 'client' ? 'border-accent-600 bg-accent-700 text-white' : 'border-slate-700 bg-ink-800 text-slate-100'
                                    }`}
                                >
                                    {m.body}
                                </div>
                            </div>
                        ),
                )}
            </div>

            {data.done && (
                <Card accent="emerald" className="px-4 py-5 text-sm text-emerald-200">
                    ИИ закончил уточняющие вопросы. Проверьте сводку и хронологию во вкладке «Обзор», затем загрузите документы и
                    передайте дело юристу. Здесь можно и дальше задавать ИИ вопросы по вашей ситуации.
                </Card>
            )}

            {!data.done && (
                <p className="text-xs text-slate-500">
                    Совет: указывайте точные даты (например, «15 марта» или «в прошлый четверг») — это поможет сформировать
                    хронологию дела.
                </p>
            )}

            <form
                onSubmit={(e) => {
                    e.preventDefault()
                    if (answer.trim()) submit.mutate()
                }}
                className="flex gap-2"
            >
                <Textarea
                    value={answer}
                    onChange={(e) => setAnswer(e.target.value)}
                    rows={2}
                    placeholder={data.done ? 'Задайте вопрос ИИ…' : 'Ваш ответ…'}
                    className="flex-1 resize-none"
                    onKeyDown={(e) => {
                        if (e.key === 'Enter' && !e.shiftKey) {
                            e.preventDefault()
                            if (answer.trim()) submit.mutate()
                        }
                    }}
                />
                <Button type="submit" loading={submit.isPending} disabled={!answer.trim()}>
                    Отправить
                </Button>
            </form>
            {submit.isError && <ErrorState message={(submit.error as ApiRequestError).message} />}
            <div ref={bottomRef} />
        </div>
    )
}