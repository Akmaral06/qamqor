import { useParams, useSearchParams } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { claimCase, getCase, setCaseStatus } from '../../api/cases'
import { getUnreadCountForCase } from '../../api/messages'
import { Spinner, ErrorState, Card, StatusBadge } from '../../components/ui/Feedback'
import { Reveal } from '../../components/ui/Reveal'
import { Button } from '../../components/ui/Button'
import { Select } from '../../components/ui/Field'
import { Tabs } from '../../components/ui/Tabs'
import { ApiRequestError } from '../../api/client'
import { DocumentsPanel } from '../cases/DocumentsPanel'
import { Timeline } from '../cases/Timeline'
import { GapsList } from '../cases/GapsList'
import { TaskBoard } from '../cases/TaskBoard'
import { MessageThread } from '../cases/MessageThread'
import type { CaseStatus } from '../../api/types'
import { useAuthStore } from '../../store/authStore'

const workStatuses: CaseStatus[] = ['assigned', 'in_progress', 'resolved', 'closed']

export function LawyerCaseWorkspacePage() {
    const { id } = useParams<{ id: string }>()
    const currentUserId = useAuthStore((s) => s.user?.id)
    const queryClient = useQueryClient()
    // Keep the active tab in the URL so a page refresh doesn't jump back to
    // "Обзор".
    const [searchParams, setSearchParams] = useSearchParams()
    const activeTab = searchParams.get('tab') ?? 'overview'

    const { data: caseData, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['case', id],
        queryFn: () => getCase(id!),
        enabled: Boolean(id),
    })

    const { data: unreadCount } = useQuery({
        queryKey: ['case-unread-count', id],
        queryFn: () => getUnreadCountForCase(id!),
        enabled: Boolean(id),
        refetchInterval: 20000,
    })

    const invalidateCase = () => queryClient.invalidateQueries({ queryKey: ['case', id] })
    const claim = useMutation({ mutationFn: () => claimCase(id!), onSuccess: invalidateCase })
    const changeStatus = useMutation({
        mutationFn: (status: CaseStatus) => setCaseStatus(id!, status),
        onSuccess: invalidateCase,
    })

    if (!id) return null
    if (isLoading) return <Spinner label="Загружаем дело…" />
    if (isError) return <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />
    if (!caseData) return null

    const isMine = caseData.lawyer_id === currentUserId
    const isUnassigned = !caseData.lawyer_id

    return (
        <div className="space-y-6">
            <Reveal className="flex items-start justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold text-white">{caseData.title}</h1>
                    <p className="text-sm text-slate-400">
                        {caseData.category} · Клиент: {caseData.client_name}
                    </p>
                </div>
                <div className="flex items-center gap-3">
                    <StatusBadge status={caseData.status} />
                    {isUnassigned && (
                        <Button onClick={() => claim.mutate()} loading={claim.isPending}>
                            Взять в работу
                        </Button>
                    )}
                    {isMine && (
                        <Select
                            value={caseData.status}
                            onChange={(e) => changeStatus.mutate(e.target.value as CaseStatus)}
                            className="w-44"
                        >
                            {workStatuses.map((s) => (
                                <option key={s} value={s}>
                                    {s}
                                </option>
                            ))}
                        </Select>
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
                                        {caseData.summary || 'Клиент ещё не завершил диалог с ИИ.'}
                                    </p>
                                </Card>
                                <GapsList caseId={id} />
                            </div>
                        ),
                    },
                    { key: 'documents', label: 'Документы', content: <DocumentsPanel caseId={id} canManage={isMine} /> },
                    { key: 'timeline', label: 'Хронология', content: <Timeline caseId={id} /> },
                    { key: 'tasks', label: 'Задачи', content: <TaskBoard caseId={id} /> },
                    {
                        key: 'messages',
                        label: 'Сообщения',
                        badge: unreadCount,
                        content: (
                            <div className="h-96">
                                <MessageThread
                                    caseId={id}
                                    canSend={isMine}
                                    lockedHint="Возьмите дело в работу, чтобы писать сообщения клиенту."
                                />
                            </div>
                        ),
                    },
                ]}
            />
        </div>
    )
}