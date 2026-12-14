import { Navigate, Route, Routes } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { LandingPage } from './features/landing/LandingPage'
import { LoginPage } from './features/auth/LoginPage'
import { RegisterPage } from './features/auth/RegisterPage'
import { ClientDashboardPage } from './features/client/ClientDashboardPage'
import { NewCasePage } from './features/client/NewCasePage'
import { ClientCaseDetailPage } from './features/client/ClientCaseDetailPage'
import { LawyerDashboardPage } from './features/lawyer/LawyerDashboardPage'
import { LawyerCaseWorkspacePage } from './features/lawyer/LawyerCaseWorkspacePage'
import { MessagesInboxPage } from './features/messages/MessagesInboxPage'
import { ArticlesListPage } from './features/articles/ArticlesListPage'
import { ArticleDetailPage } from './features/articles/ArticleDetailPage'
import { ArticleEditorPage } from './features/articles/ArticleEditorPage'
import { AdminUsersPage } from './features/admin/AdminUsersPage'
import { AdminStatsPage } from './features/admin/AdminStatsPage'
import { AppShell } from './components/layout/AppShell'
import { ProtectedRoute } from './app/ProtectedRoute'
import { useAuthStore } from './store/authStore'
import { homeFor } from './hooks/useAuth'
import { getUnreadCount } from './api/messages'

function useUnreadBadge() {
    const { data } = useQuery({
        queryKey: ['unread-count'],
        queryFn: getUnreadCount,
        refetchInterval: 20000,
    })
    return data
}

function ClientLayout({ children }: { children: React.ReactNode }) {
    const unread = useUnreadBadge()
    return (
        <AppShell
            navItems={[
                { to: '/client', label: 'Мои обращения' },
                { to: '/client/new', label: 'Новое обращение' },
                { to: '/client/messages', label: 'Сообщения', badge: unread },
                { to: '/client/articles', label: 'Статьи' },
            ]}
        >
            {children}
        </AppShell>
    )
}

function LawyerLayout({ children }: { children: React.ReactNode }) {
    const unread = useUnreadBadge()
    return (
        <AppShell
            navItems={[
                { to: '/lawyer', label: 'Дела' },
                { to: '/lawyer/messages', label: 'Сообщения', badge: unread },
                { to: '/lawyer/articles', label: 'Статьи' },
            ]}
        >
            {children}
        </AppShell>
    )
}

function AdminLayout({ children }: { children: React.ReactNode }) {
    return (
        <AppShell
            navItems={[
                { to: '/admin', label: 'Статистика' },
                { to: '/admin/users', label: 'Пользователи' },
                { to: '/admin/articles', label: 'Статьи' },
            ]}
        >
            {children}
        </AppShell>
    )
}

function RootRedirect() {
    const user = useAuthStore((s) => s.user)
    // Logged-in users land straight in their workspace; everyone else sees
    // the public marketing/intro page instead of being bounced to the login
    // form immediately.
    if (user) return <Navigate to={homeFor(user.role)} replace />
    return <LandingPage />
}

export default function App() {
    return (
        <Routes>
            <Route path="/" element={<RootRedirect />} />
            {/* Unlike "/", this always shows the marketing page, even for a
          logged-in user - it's what the "Qamqor" logo in the app sidebar
          links to, since "/" would just bounce them straight back to their
          dashboard via RootRedirect above. */}
            <Route path="/about" element={<LandingPage />} />
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />

            <Route
                path="/client"
                element={
                    <ProtectedRoute roles={['client']}>
                        <ClientLayout>
                            <ClientDashboardPage />
                        </ClientLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/client/new"
                element={
                    <ProtectedRoute roles={['client']}>
                        <ClientLayout>
                            <NewCasePage />
                        </ClientLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/client/messages"
                element={
                    <ProtectedRoute roles={['client']}>
                        <ClientLayout>
                            <MessagesInboxPage />
                        </ClientLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/client/articles"
                element={
                    <ProtectedRoute roles={['client']}>
                        <ClientLayout>
                            <ArticlesListPage />
                        </ClientLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/client/articles/:id"
                element={
                    <ProtectedRoute roles={['client']}>
                        <ClientLayout>
                            <ArticleDetailPage />
                        </ClientLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/client/:id"
                element={
                    <ProtectedRoute roles={['client']}>
                        <ClientLayout>
                            <ClientCaseDetailPage />
                        </ClientLayout>
                    </ProtectedRoute>
                }
            />

            <Route
                path="/lawyer"
                element={
                    <ProtectedRoute roles={['lawyer']}>
                        <LawyerLayout>
                            <LawyerDashboardPage />
                        </LawyerLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/lawyer/messages"
                element={
                    <ProtectedRoute roles={['lawyer']}>
                        <LawyerLayout>
                            <MessagesInboxPage />
                        </LawyerLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/lawyer/articles"
                element={
                    <ProtectedRoute roles={['lawyer']}>
                        <LawyerLayout>
                            <ArticlesListPage />
                        </LawyerLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/lawyer/articles/:id"
                element={
                    <ProtectedRoute roles={['lawyer']}>
                        <LawyerLayout>
                            <ArticleDetailPage />
                        </LawyerLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/lawyer/:id"
                element={
                    <ProtectedRoute roles={['lawyer']}>
                        <LawyerLayout>
                            <LawyerCaseWorkspacePage />
                        </LawyerLayout>
                    </ProtectedRoute>
                }
            />

            <Route
                path="/admin"
                element={
                    <ProtectedRoute roles={['admin']}>
                        <AdminLayout>
                            <AdminStatsPage />
                        </AdminLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/admin/users"
                element={
                    <ProtectedRoute roles={['admin']}>
                        <AdminLayout>
                            <AdminUsersPage />
                        </AdminLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/admin/articles"
                element={
                    <ProtectedRoute roles={['admin']}>
                        <AdminLayout>
                            <ArticlesListPage />
                        </AdminLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/admin/articles/new"
                element={
                    <ProtectedRoute roles={['admin']}>
                        <AdminLayout>
                            <ArticleEditorPage />
                        </AdminLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/admin/articles/:id/edit"
                element={
                    <ProtectedRoute roles={['admin']}>
                        <AdminLayout>
                            <ArticleEditorPage />
                        </AdminLayout>
                    </ProtectedRoute>
                }
            />
            <Route
                path="/admin/articles/:id"
                element={
                    <ProtectedRoute roles={['admin']}>
                        <AdminLayout>
                            <ArticleDetailPage />
                        </AdminLayout>
                    </ProtectedRoute>
                }
            />

            <Route path="*" element={<RootRedirect />} />
        </Routes>
    )
}