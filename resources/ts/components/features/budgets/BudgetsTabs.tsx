import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { pages } from '@/app/pages'

interface BudgetsTabsProps {
    active: 'budgets' | 'envelopes'
    /** The page under the tabs: it is the panel of the active tab. */
    children: ReactNode
}

/** The tabs of the Budgets section: each one is a page of its own, so each has its own address. */
export function BudgetsTabs({ active, children }: BudgetsTabsProps) {
    const { t } = useTranslation('pages')
    return (
        <Tabs value={active} className="mb-4">
            <TabsList>
                <TabsTrigger value="budgets" asChild>
                    <Link to={pages.budgets.path}>{t('budgets.tabs.budgets')}</Link>
                </TabsTrigger>
                <TabsTrigger value="envelopes" asChild>
                    <Link to={pages.budgetsEnvelopes.path}>{t('budgets.tabs.envelopes')}</Link>
                </TabsTrigger>
            </TabsList>
            <TabsContent value={active}>{children}</TabsContent>
        </Tabs>
    )
}
