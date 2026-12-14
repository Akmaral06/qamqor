import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { listUsers, setUserActive, setUserRole } from '../../api/admin'
import { Spinner, ErrorState, EmptyState, Card } from '../../components/ui/Feedback'
import { Pagination } from '../../components/ui/Pagination'
import { Input, Select } from '../../components/ui/Field'
import { Button } from '../../components/ui/Button'
import { PageBanner } from '../../components/layout/PageBanner'
import { Reveal } from '../../components/ui/Reveal'
import { UsersIcon } from '../../components/ui/icons'
import { ApiRequestError } from '../../api/client'
import type { UserRole } from '../../api/types'

export function AdminUsersPage() {
  const queryClient = useQueryClient()
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [role, setRole] = useState<UserRole | ''>('')

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['admin-users', { page, search, role }],
    queryFn: () => listUsers({ page, page_size: 15, search: search || undefined, role: role || undefined }),
  })

  const invalidate = () => queryClient.invalidateQueries({ queryKey: ['admin-users'] })
  const toggleActive = useMutation({
    mutationFn: ({ id, active }: { id: string; active: boolean }) => setUserActive(id, active),
    onSuccess: invalidate,
  })
  const changeRole = useMutation({
    mutationFn: ({ id, role }: { id: string; role: UserRole }) => setUserRole(id, role),
    onSuccess: invalidate,
  })

  return (
      <div className="space-y-6">
        <PageBanner
            icon={UsersIcon}
            eyebrow="Админ"
            title="Пользователи"
            subtitle="Роли и доступ всех аккаунтов платформы."
            image="https://images.unsplash.com/photo-1521791136064-7986c2920216?fm=jpg&q=70&w=1400&auto=format&fit=crop"
        />

        <div className="flex gap-3">
          <Input
              placeholder="Поиск по имени или email…"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value)
                setPage(1)
              }}
              className="w-72"
          />
          <Select
              value={role}
              onChange={(e) => {
                setRole(e.target.value as UserRole | '')
                setPage(1)
              }}
              className="w-48"
          >
            <option value="">Все роли</option>
            <option value="client">Клиент</option>
            <option value="lawyer">Юрист</option>
            <option value="admin">Администратор</option>
          </Select>
        </div>

        {isLoading && <Spinner label="Загружаем пользователей…" />}
        {isError && <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />}
        {data && data.data.length === 0 && <EmptyState title="Пользователи не найдены" />}

        {data && data.data.length > 0 && (
            <Reveal>
              <Card>
                <table className="w-full text-sm">
                  <thead>
                  <tr className="border-b border-slate-800 text-left text-xs uppercase tracking-wide text-slate-500">
                    <th className="px-4 py-2">Имя</th>
                    <th className="px-4 py-2">Email</th>
                    <th className="px-4 py-2">Роль</th>
                    <th className="px-4 py-2">Статус</th>
                    <th className="px-4 py-2" />
                  </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-800">
                  {data.data.map((u) => (
                      <tr key={u.id}>
                        <td className="px-4 py-2 font-medium text-slate-100">{u.full_name}</td>
                        <td className="px-4 py-2 text-slate-400">{u.email}</td>
                        <td className="px-4 py-2">
                          <Select
                              value={u.role}
                              onChange={(e) => changeRole.mutate({ id: u.id, role: e.target.value as UserRole })}
                              className="w-36"
                          >
                            <option value="client">Клиент</option>
                            <option value="lawyer">Юрист</option>
                            <option value="admin">Администратор</option>
                          </Select>
                        </td>
                        <td className="px-4 py-2">
                    <span className={u.is_active ? 'text-emerald-400' : 'text-red-400'}>
                      {u.is_active ? 'Активен' : 'Отключён'}
                    </span>
                        </td>
                        <td className="px-4 py-2 text-right">
                          <Button
                              variant="secondary"
                              onClick={() => toggleActive.mutate({ id: u.id, active: !u.is_active })}
                          >
                            {u.is_active ? 'Отключить' : 'Включить'}
                          </Button>
                        </td>
                      </tr>
                  ))}
                  </tbody>
                </table>
                <Pagination meta={data.meta} onPageChange={setPage} />
              </Card>
            </Reveal>
        )}
      </div>
  )
}