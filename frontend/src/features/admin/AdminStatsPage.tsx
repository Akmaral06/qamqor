import { useQuery } from '@tanstack/react-query'
import { fetchStats } from '../../api/admin'
import { Spinner, ErrorState, StatCard } from '../../components/ui/Feedback'
import { PageBanner } from '../../components/layout/PageBanner'
import { Reveal } from '../../components/ui/Reveal'
import { ApiRequestError } from '../../api/client'
import { UsersIcon, ShieldIcon, FolderIcon, DocumentIcon, AlertIcon, ScaleIcon, CheckCircleIcon } from '../../components/ui/icons'

export function AdminStatsPage() {
    const { data, isLoading, isError, error, refetch } = useQuery({ queryKey: ['admin-stats'], queryFn: fetchStats })

    if (isLoading) return <Spinner label="Загружаем статистику…" />
    if (isError) return <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />
    if (!data) return null

    return (
        <div className="space-y-8">
            <PageBanner
                icon={ScaleIcon}
                eyebrow="Админ"
                title="Статистика системы"
                subtitle="Общая картина по пользователям и делам на платформе."
                image="https://images.unsplash.com/photo-1505664194779-8beaceb93744?fm=jpg&q=70&w=1400&auto=format&fit=crop"
            />

            <section className="space-y-3">
                <h2 className="text-xs font-semibold uppercase tracking-[0.2em] text-slate-400">Пользователи</h2>
                <div className="grid grid-cols-3 gap-4">
                    {[
                        { icon: <UsersIcon />, label: 'Клиенты', value: data.total_clients, accent: 'brand' as const },
                        { icon: <ScaleIcon />, label: 'Юристы', value: data.total_lawyers, accent: 'slate' as const },
                        { icon: <ShieldIcon />, label: 'Администраторы', value: data.total_admins, accent: 'slate' as const },
                    ].map((s, i) => (
                        <Reveal key={s.label} delay={i * 80}>
                            <StatCard icon={s.icon} label={s.label} value={s.value} accent={s.accent} />
                        </Reveal>
                    ))}
                </div>
            </section>

            <section className="space-y-3">
                <h2 className="text-xs font-semibold uppercase tracking-[0.2em] text-slate-400">Дела по статусам</h2>
                <div className="grid grid-cols-4 gap-4">
                    {[
                        { icon: <DocumentIcon />, label: 'Черновики', value: data.cases.draft, accent: 'slate' as const },
                        { icon: <FolderIcon />, label: 'Отправлено', value: data.cases.submitted, accent: 'amber' as const },
                        { icon: <AlertIcon />, label: 'На проверке ИИ', value: data.cases.in_review, accent: 'amber' as const },
                        { icon: <FolderIcon />, label: 'Назначено', value: data.cases.assigned, accent: 'brand' as const },
                        { icon: <FolderIcon />, label: 'В работе', value: data.cases.in_progress, accent: 'brand' as const },
                        { icon: <CheckCircleIcon />, label: 'Решено', value: data.cases.resolved, accent: 'emerald' as const },
                        { icon: <CheckCircleIcon />, label: 'Закрыто', value: data.cases.closed, accent: 'slate' as const },
                    ].map((s, i) => (
                        <Reveal key={s.label} delay={i * 70}>
                            <StatCard icon={s.icon} label={s.label} value={s.value} accent={s.accent} />
                        </Reveal>
                    ))}
                </div>
            </section>
        </div>
    )
}