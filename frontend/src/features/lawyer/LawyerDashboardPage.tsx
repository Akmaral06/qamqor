import { Tabs } from '../../components/ui/Tabs'
import { CaseListTable } from '../cases/CaseListTable'
import { PageBanner } from '../../components/layout/PageBanner'
import { ScaleIcon } from '../../components/ui/icons'

export function LawyerDashboardPage() {
    return (
        <div className="space-y-6">
            <PageBanner
                icon={ScaleIcon}
                eyebrow="Юрист"
                title="Рабочее пространство юриста"
                subtitle="Берите дела из очереди или работайте с уже назначенными вам."
                image="https://images.unsplash.com/photo-1589391886645-d51941baf7fb?fm=jpg&q=70&w=1400&auto=format&fit=crop"
            />
            <Tabs
                tabs={[
                    {
                        key: 'pool',
                        label: 'Очередь (не назначено)',
                        content: (
                            <CaseListTable
                                basePath="/lawyer"
                                fixedParams={{ pool: true }}
                                emptyHint="Новые обращения появятся здесь после отправки клиентом."
                                showClientColumn
                            />
                        ),
                    },
                    {
                        key: 'mine',
                        label: 'Мои дела',
                        content: (
                            <CaseListTable
                                basePath="/lawyer"
                                emptyHint="Возьмите дело из очереди, чтобы начать работу."
                                showClientColumn
                            />
                        ),
                    },
                ]}
            />
        </div>
    )
}