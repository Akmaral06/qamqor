import { useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { getMessagesInbox } from '../../api/messages'
import { Spinner, ErrorState, Card, EmptyState } from '../../components/ui/Feedback'
import { Reveal } from '../../components/ui/Reveal'
import { ApiRequestError } from '../../api/client'
import { useAuthStore } from '../../store/authStore'

export function MessagesInboxPage() {
    const navigate = useNavigate()
    const role = useAuthStore((s) => s.user?.role)
    const basePath = role === 'lawyer' ? '/lawyer' : '/client'

    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['messages-inbox'],
        queryFn: getMessagesInbox,
        refetchInterval: 15000,
    })

    return (
        <div className="space-y-6">
            <div>
                <h1 className="text-2xl font-bold text-white">Сообщения</h1>
                <p className="text-sm text-slate-400">Все переписки по вашим делам в одном месте.</p>
            </div>

            {isLoading && <Spinner label="Загружаем сообщения…" />}
            {isError && <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />}
            {data && data.length === 0 && (
                <EmptyState title="Сообщений пока нет" hint="Переписка появится здесь, как только по делу напишет юрист." />
            )}

            <div className="space-y-2">
                {data?.map((item, i) => (
                    <Reveal key={item.case_id} delay={(i % 8) * 50}>
                        <button
                            onClick={() => navigate(`${basePath}/${item.case_id}?tab=messages`)}
                            className="block w-full text-left"
                        >
                            <Card
                                hover
                                className={`flex items-start justify-between gap-4 p-4 ${
                                    item.unread_count > 0 ? 'border-accent-700' : ''
                                }`}
                            >
                                <div className="min-w-0 flex-1">
                                    <div className="flex items-center gap-2">
                                        <p className="truncate text-sm font-semibold text-white">{item.case_title}</p>
                                        {item.unread_count > 0 && (
                                            <span className="flex h-5 min-w-5 shrink-0 items-center justify-center rounded-full bg-accent-600 px-1.5 text-[11px] font-semibold text-white">
                      {item.unread_count}
                    </span>
                                        )}
                                    </div>
                                    <p className="mt-0.5 text-xs text-slate-500">{item.counterpart_name || 'Юрист ещё не назначен'}</p>
                                    <p className="mt-1 truncate text-sm text-slate-300">{item.last_message}</p>
                                </div>
                                <span className="shrink-0 text-xs text-slate-500">
                {new Date(item.last_message_at).toLocaleString('ru-RU')}
              </span>
                            </Card>
                        </button>
                    </Reveal>
                ))}
            </div>
        </div>
    )
}