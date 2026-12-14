import { useQuery } from '@tanstack/react-query'
import { getTimeline } from '../../api/cases'
import { Spinner, ErrorState, EmptyState, Card } from '../../components/ui/Feedback'
import { ApiRequestError } from '../../api/client'

const sourceLabel: Record<string, string> = {
  client: 'От клиента',
  ai: 'ИИ (авто)',
  lawyer: 'От юриста',
  system: 'Система',
}

export function Timeline({ caseId }: { caseId: string }) {
  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['timeline', caseId],
    queryFn: () => getTimeline(caseId),
  })

  if (isLoading) return <Spinner label="Загружаем хронологию…" />
  if (isError) return <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />
  if (!data || data.length === 0)
    return <EmptyState title="Хронология пуста" hint="Даты пока не найдены в описании или ответах клиента." />

  return (
    <ol className="space-y-0">
      {data.map((event, i) => (
        <li key={event.id} className="relative flex gap-4 pb-6 last:pb-0">
          <div className="flex flex-col items-center">
            <span className="z-10 h-2.5 w-2.5 rounded-full bg-accent-500" />
            {i < data.length - 1 && <span className="w-px flex-1 bg-slate-800" />}
          </div>
          <Card className="-mt-1 flex-1 px-4 py-3">
            <div className="flex items-center justify-between gap-2">
              <span className="text-sm font-semibold text-slate-100">
                {new Date(event.event_date).toLocaleDateString('ru-RU')}
              </span>
              <span className="text-xs text-slate-500">{sourceLabel[event.source] ?? event.source}</span>
            </div>
            <p className="mt-1 text-sm text-slate-400">{event.description || event.title}</p>
          </Card>
        </li>
      ))}
    </ol>
  )
}
