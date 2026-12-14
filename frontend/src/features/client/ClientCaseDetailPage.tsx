import { useParams, useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { getCase, submitCase } from '../../api/cases'
import { getUnreadCountForCase } from '../../api/messages'
import { Spinner, ErrorState, Card, StatusBadge } from '../../components/ui/Feedback'
import { Reveal } from '../../components/ui/Reveal'
import { Button } from '../../components/ui/Button'
import { Tabs } from '../../components/ui/Tabs'
import { ApiRequestError } from '../../api/client'
import { IntakeChat } from './IntakeChat'
import { DocumentsPanel } from '../cases/DocumentsPanel'
import { Timeline } from '../cases/Timeline'
import { GapsList } from '../cases/GapsList'
import { MessageThread } from '../cases/MessageThread'

export function ClientCaseDetailPage() {
    const { id } = useParams<{ id: string }>()
    const queryClient = useQueryClient()
    // The active tab is kept in the URL (?tab=...) instead of plain component
    // state, so refreshing the page stays on the same tab instead of jumping
    // back to "Обзор".
    const [searchParams, setSearchParams] = useSearchParams()
    const activeTab = searchParams.get('tab') ?? 'overview'

    const { data: caseData, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['case', id],
        queryFn: () => getCase(id!),
        enabled: Boolean(id),
    })

    const submit = useMutation({
        mutationFn: () => submitCase(id!),
        onSuccess: () => queryClient.invalidateQueries({ queryKey: ['case', id] }),
    })

    const hasLawyer = Boolean(caseData?.lawyer_id)
    const { data: unreadCount } = useQuery({
        queryKey: ['case-unread-count', id],
        queryFn: () => getUnreadCountForCase(id!),
        enabled: Boolean(id) && hasLawyer,
        refetchInterval: 20000,
    })

    if (!id) return null
    if (isLoading) return <Spinner label="Загружаем дело…" />
    if (isError) return <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />
    if (!caseData) return null

    const canSubmit = caseData.status === 'draft' || caseData.status === 'in_review'

    return (
        <div className="space-y-6">
            <Reveal className="flex items-start justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold text-white">{caseData.title}</h1>
                    <p className="text-sm text-slate-400">{caseData.category}</p>
                </div>
                <div className="flex items-center gap-3">
                    <StatusBadge status={caseData.status} />
                    {canSubmit && (
                        <Button onClick={() => submit.mutate()} loading={submit.isPending}>
                            Передать юристу
                        </Button>
                    )}
                </div>
            </Reveal>

            <Tabs
                activeKey={activeTab}
                onChange={(key) =>
                    setSearchParams(
                        (prev) => {
                            const next = new URLSearchParams(prev)
                            next.set('tab', key)
                            return next
                        },
                        { replace: true },
                    )
                }
                tabs={[
                    {
                        key: 'overview',
                        label: 'Обзор',
                        content: (
                            <div className="space-y-4">
                                <Card className="p-4">
                                    <h3 className="mb-2 text-sm font-semibold uppercase tracking-wide text-slate-400">Описание ситуации</h3>
                                    <p className="whitespace-pre-line text-sm text-slate-300">
                                        {caseData.summary || 'Описание появится после ответа на первый уточняющий вопрос ИИ.'}
                                    </p>
                                </Card>
                                <GapsList caseId={id} />
                                {caseData.lawyer_name && (
                                    <Card className="p-4 text-sm text-slate-300">Юрист по делу: {caseData.lawyer_name}</Card>
                                )}
                            </div>
                        ),
                    },
                    { key: 'intake', label: 'Диалог с ИИ', content: <IntakeChat caseId={id} /> },
                    { key: 'documents', label: 'Документы', content: <DocumentsPanel caseId={id} canManage /> },
                    { key: 'timeline', label: 'Хронология', content: <Timeline caseId={id} /> },
                    ...(hasLawyer
                        ? [
                            {
                                key: 'messages',
                                label: 'Сообщения',
                                badge: unreadCount,
                                content: (
                                    <div className="h-96">
                                        <MessageThread caseId={id} />
                                    </div>
                                ),
                            },
                        ]
                        : []),
                ]}
            />
        </div>
    )
}