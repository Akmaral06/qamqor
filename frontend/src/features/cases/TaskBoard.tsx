import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { createTask, deleteTask, listTasks, setTaskStatus } from '../../api/tasks'
import { Spinner, ErrorState, EmptyState, Card } from '../../components/ui/Feedback'
import { Button } from '../../components/ui/Button'
import { Input } from '../../components/ui/Field'
import { ApiRequestError } from '../../api/client'
import type { TaskStatus } from '../../api/types'

const nextStatus: Record<TaskStatus, TaskStatus> = { open: 'in_progress', in_progress: 'done', done: 'open' }
const statusLabel: Record<TaskStatus, string> = { open: 'Открыта', in_progress: 'В работе', done: 'Готово' }

export function TaskBoard({ caseId }: { caseId: string }) {
  const queryClient = useQueryClient()
  const [title, setTitle] = useState('')

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['tasks', caseId],
    queryFn: () => listTasks(caseId),
  })

  const invalidate = () => queryClient.invalidateQueries({ queryKey: ['tasks', caseId] })

  const create = useMutation({
    mutationFn: () => createTask(caseId, { title }),
    onSuccess: () => {
      setTitle('')
      invalidate()
    },
  })
  const cycle = useMutation({
    mutationFn: ({ id, status }: { id: string; status: TaskStatus }) => setTaskStatus(id, status),
    onSuccess: invalidate,
  })
  const remove = useMutation({ mutationFn: deleteTask, onSuccess: invalidate })

  return (
    <div className="space-y-4">
      <form
        onSubmit={(e) => {
          e.preventDefault()
          if (title.trim()) create.mutate()
        }}
        className="flex gap-2"
      >
        <Input
          placeholder="Например: запросить у клиента приказ об увольнении"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          className="flex-1"
        />
        <Button type="submit" loading={create.isPending} disabled={!title.trim()}>
          Добавить задачу
        </Button>
      </form>

      {isLoading && <Spinner label="Загружаем задачи…" />}
      {isError && <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />}
      {data && data.length === 0 && <EmptyState title="Задач по делу пока нет" />}

      {data && data.length > 0 && (
        <ul className="space-y-2">
          {data.map((task) => (
            <Card key={task.id} className="flex items-center justify-between gap-3 px-4 py-3">
              <div>
                <p className={`text-sm font-medium ${task.status === 'done' ? 'text-slate-500 line-through' : 'text-slate-100'}`}>
                  {task.title}
                </p>
                {task.due_date && (
                  <p className="text-xs text-slate-500">Срок: {new Date(task.due_date).toLocaleDateString('ru-RU')}</p>
                )}
              </div>
              <div className="flex shrink-0 items-center gap-2">
                <Button
                  variant="secondary"
                  onClick={() => cycle.mutate({ id: task.id, status: nextStatus[task.status] })}
                >
                  {statusLabel[task.status]}
                </Button>
                <Button variant="ghost" className="text-red-400 hover:text-red-300" onClick={() => remove.mutate(task.id)}>
                  ✕
                </Button>
              </div>
            </Card>
          ))}
        </ul>
      )}
    </div>
  )
}
