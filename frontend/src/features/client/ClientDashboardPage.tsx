import { Link } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { CaseListTable } from '../cases/CaseListTable'
import { PageBanner } from '../../components/layout/PageBanner'
import { FolderIcon } from '../../components/ui/icons'

export function ClientDashboardPage() {
    return (
        <div className="space-y-6">
            <PageBanner
                icon={FolderIcon}
                eyebrow="Клиент"
                title="Мои обращения"
                subtitle="Опишите ситуацию — ИИ поможет подготовить дело для юриста."
                image="https://images.unsplash.com/photo-1521791136064-7986c2920216?fm=jpg&q=70&w=1400&auto=format&fit=crop"
                action={
                    <Link to="/client/new">
                        <Button>Новое обращение</Button>
                    </Link>
                }
            />
            <CaseListTable basePath="/client" emptyHint="Нажмите «Новое обращение», чтобы начать." />
        </div>
    )
}