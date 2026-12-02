import { lazy, Suspense } from 'react'
import { createBrowserRouter, Navigate } from 'react-router-dom'
import { AppLayout } from '@/components/layout/AppLayout'
import { AuthProvider } from '@/components/providers/AuthProvider'
import { useUser } from '@/stores/auth'
import { ErrorBoundary } from '@/components/shared/page/ErrorBoundary'
import { childPath, pages, subPath } from './pages'

// Auth pages
const LoginPage = lazy(() => import('@/pages/auth/login'))
const SetupPage = lazy(() => import('@/pages/onboarding/admin'))
const ServerSetupPage = lazy(() => import('@/pages/onboarding/server'))
const Setup2FAPage = lazy(() => import('@/pages/auth/setup-2fa'))
const SsoCallbackPage = lazy(() => import('@/pages/auth/sso-callback'))
const SetPasswordPage = lazy(() => import('@/pages/auth/set-password'))
const VerifyEmailPage = lazy(() => import('@/pages/auth/verify-email'))
const InvitePage = lazy(() => import('@/pages/invite'))
const OAuthConsentPage = lazy(() => import('@/pages/oauth/consent'))

// Protected pages
const DashboardPage = lazy(() => import('@/pages/dashboard'))
const TransactionsPage = lazy(() => import('@/pages/transactions'))
const AccountsPage = lazy(() => import('@/pages/accounts'))
const InactiveAccountsPage = lazy(() => import('@/pages/accounts/inactive'))
const ReconciliationsPage = lazy(() => import('@/pages/reconciliations'))
const CategoriesPage = lazy(() => import('@/pages/categories'))
const CurrenciesPage = lazy(() => import('@/pages/currencies'))
const BudgetsPage = lazy(() => import('@/pages/budgets'))
const EnvelopesPage = lazy(() => import('@/pages/envelopes'))
const TagsPage = lazy(() => import('@/pages/tags'))
const DebtsPage = lazy(() => import('@/pages/debts'))
const RecurringPage = lazy(() => import('@/pages/recurring'))
const AutomationPage = lazy(() => import('@/pages/automation'))
const AutomationLogsPage = lazy(() => import('@/pages/automation/[id]/logs'))

const ReportsPage = lazy(() => import('@/pages/reports'))
const reportRoute = (name: 'OverviewRoute' | 'CashFlowRoute' | 'ExpensesRoute' | 'IncomeRoute' | 'NetWorthRoute') =>
    lazy(() => import('@/pages/reports/routes').then((m) => ({ default: m[name] })))
const ReportOverview = reportRoute('OverviewRoute')
const ReportCashFlow = reportRoute('CashFlowRoute')
const ReportExpenses = reportRoute('ExpensesRoute')
const ReportIncome = reportRoute('IncomeRoute')
const ReportNetWorth = reportRoute('NetWorthRoute')
// Settings: the current space and the user's own.
const SpaceSettingsPage = lazy(() => import('@/pages/settings/space'))
const SecuritySettingsPage = lazy(() => import('@/pages/settings/security'))
const PasskeySettingsPage = lazy(() => import('@/pages/settings/passkeys'))
const ApiSettingsPage = lazy(() => import('@/pages/settings/api'))
const ImportSettingsPage = lazy(() => import('@/pages/settings/import'))
const SpaceActionsPage = lazy(() => import('@/pages/settings/actions'))
const SpaceBackupsPage = lazy(() => import('@/pages/settings/backups'))
// Administration: server admins.
const AdminSystemPage = lazy(() => import('@/pages/admin/system'))
const AdminChecksPage = lazy(() => import('@/pages/admin/checks'))
const AdminMonitoringPage = lazy(() => import('@/pages/admin/monitoring'))
const AdminSsoPage = lazy(() => import('@/pages/admin/sso'))
const AdminSecurityPage = lazy(() => import('@/pages/admin/security'))
const ProviderCreatePage = lazy(() => import('@/pages/admin/providers/create'))
const ProviderEditPage = lazy(() => import('@/pages/admin/providers/[id]/edit'))
const SystemBackupsPage = lazy(() => import('@/pages/admin/backups'))
const AdminUsersPage = lazy(() => import('@/pages/admin/users'))
const AdminSpacesPage = lazy(() => import('@/pages/admin/spaces'))

/** Server administration: others are sent home (the API refuses them anyway). */
function AdminOnly({ children }: { children: React.ReactNode }) {
    return useUser()?.role === 'admin' ? <>{children}</> : <Navigate to="/" replace />
}

const admin = (Component: React.LazyExoticComponent<() => React.JSX.Element>) => (
    <AdminOnly>{withSuspense(Component)}</AdminOnly>
)

const NotFoundPage = lazy(() => import('@/pages/not-found'))

const withSuspense = (Component: React.LazyExoticComponent<() => React.JSX.Element>) => (
    <ErrorBoundary>
        <Suspense
            fallback={
                <div className="flex items-center justify-center min-h-[200px]">
                    <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
                </div>
            }
        >
            <Component />
        </Suspense>
    </ErrorBoundary>
)

export const router = createBrowserRouter([
    // Public routes
    {
        path: pages.login.path,
        element: withSuspense(LoginPage),
    },
    {
        path: pages.setup.path,
        element: withSuspense(SetupPage),
    },
    {
        // Outside AuthProvider: an admin without a space must not land on the no-space screen.
        // Several screens: /setup/server, /setup/server/more, /mail, /sso.
        path: `${pages.serverSetup.path}/*`,
        element: withSuspense(ServerSetupPage),
    },
    {
        path: pages.setup2fa.path,
        element: withSuspense(Setup2FAPage),
    },
    {
        path: pages.ssoCallback.path,
        element: withSuspense(SsoCallbackPage),
    },
    {
        path: pages.setPassword.path,
        element: withSuspense(SetPasswordPage),
    },
    {
        path: pages.verifyEmail.path,
        element: withSuspense(VerifyEmailPage),
    },
    {
        path: pages.invite.path,
        element: withSuspense(InvitePage),
    },

    // Protected routes
    {
        element: <AuthProvider />,
        children: [
            {
                // An AI app asking for access: signed in, but no app chrome around it.
                path: pages.oauthConsent.path,
                element: withSuspense(OAuthConsentPage),
            },
            {
                // The layout sits at the root, where the dashboard is the index page.
                path: pages.dashboard.path,
                element: <AppLayout />,
                children: [
                    { index: true, element: withSuspense(DashboardPage) },
                    { path: childPath(pages.transactions), element: withSuspense(TransactionsPage) },
                    { path: childPath(pages.accounts), element: withSuspense(AccountsPage) },
                    { path: childPath(pages.accountsInactive), element: withSuspense(InactiveAccountsPage) },
                    { path: childPath(pages.accountsReconciliations), element: withSuspense(ReconciliationsPage) },
                    { path: childPath(pages.categories), element: withSuspense(CategoriesPage) },
                    { path: childPath(pages.currencies), element: withSuspense(CurrenciesPage) },
                    { path: childPath(pages.budgets), element: withSuspense(BudgetsPage) },
                    { path: childPath(pages.envelopes), element: withSuspense(EnvelopesPage) },
                    { path: 'budgets/envelopes', element: <Navigate to={pages.envelopes.path} replace /> },
                    { path: childPath(pages.tags), element: withSuspense(TagsPage) },
                    { path: childPath(pages.debts), element: withSuspense(DebtsPage) },
                    { path: childPath(pages.recurring), element: withSuspense(RecurringPage) },
                    { path: childPath(pages.automation), element: withSuspense(AutomationPage) },
                    { path: childPath(pages.automationLogs), element: withSuspense(AutomationLogsPage) },
                    {
                        path: childPath(pages.reports),
                        element: withSuspense(ReportsPage),
                        children: [
                            { index: true, element: withSuspense(ReportOverview) },
                            { path: subPath(pages.reports, pages.reportsCashFlow), element: withSuspense(ReportCashFlow) },
                            { path: subPath(pages.reports, pages.reportsExpenses), element: withSuspense(ReportExpenses) },
                            { path: subPath(pages.reports, pages.reportsIncome), element: withSuspense(ReportIncome) },
                            { path: subPath(pages.reports, pages.reportsNetWorth), element: withSuspense(ReportNetWorth) },
                            { path: '*', element: <Navigate to={pages.reports.path} replace /> },
                        ],
                    },
                    { path: childPath(pages.spaceSettings), element: withSuspense(SpaceSettingsPage) },
                    { path: childPath(pages.securitySettings), element: withSuspense(SecuritySettingsPage) },
                    { path: childPath(pages.passkeySettings), element: withSuspense(PasskeySettingsPage) },
                    { path: childPath(pages.apiSettings), element: withSuspense(ApiSettingsPage) },
                    { path: childPath(pages.importSettings), element: withSuspense(ImportSettingsPage) },
                    { path: childPath(pages.spaceActions), element: withSuspense(SpaceActionsPage) },
                    { path: childPath(pages.spaceBackups), element: withSuspense(SpaceBackupsPage) },
                    { path: childPath(pages.adminSystem), element: admin(AdminSystemPage) },
                    { path: childPath(pages.adminChecks), element: admin(AdminChecksPage) },
                    { path: childPath(pages.adminMonitoring), element: admin(AdminMonitoringPage) },
                    { path: childPath(pages.adminSso), element: admin(AdminSsoPage) },
                    { path: childPath(pages.adminSecurity), element: admin(AdminSecurityPage) },
                    { path: childPath(pages.providerCreate), element: admin(ProviderCreatePage) },
                    { path: childPath(pages.providerEdit), element: admin(ProviderEditPage) },
                    { path: childPath(pages.adminBackups), element: admin(SystemBackupsPage) },
                    { path: childPath(pages.adminUsers), element: admin(AdminUsersPage) },
                    { path: childPath(pages.adminSpaces), element: admin(AdminSpacesPage) },
                ],
            },
        ],
    },

    // 404
    { path: '*', element: withSuspense(NotFoundPage) },
])
