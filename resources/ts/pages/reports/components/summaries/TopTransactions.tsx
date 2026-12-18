import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import { intlLocale } from '@/lib/i18n/i18n'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { ChevronRight } from 'lucide-react'
import { useTransactionReportTop } from '@/hooks'
import { formatCurrency, cn } from '@/lib/utils'
import type { ReportFilters } from '../../types'
import type { ReportTransactionType } from '@/api/reports'
import { DEFAULT_CATEGORY_CHART_COLOR } from '@/constants/colors'
import { topTransactionAccount, topTransactionCategory, topTransactionTitle } from '../../top-transaction'

interface TopTransactionsProps {
    filters: ReportFilters
    type: ReportTransactionType
    limit?: number
}

function formatShortDate(dateStr: string) {
    if (!dateStr) return ''
    const parts = dateStr.split('-')
    if (parts.length !== 3) return dateStr
    const [year, month, day] = parts.map(Number)
    return new Date(year, month - 1, day).toLocaleDateString(intlLocale(), { month: 'short', day: 'numeric' })
}

export function TopTransactions({ filters, type, limit = 10 }: TopTransactionsProps) {
    const { t } = useTranslation('pages')
    const navigate = useNavigate()
    const { data, isLoading } = useTransactionReportTop(filters, type, limit)

    const transactions = data?.items || []
    const copy =
        type === 'income'
            ? {
                  title: t('reports.topIncome.title'),
                  subtitle: t('reports.topIncome.subtitle'),
                  topTotal: t('reports.topIncome.topTotal', { count: transactions.length }),
                  noData: t('reports.topIncome.noData'),
              }
            : {
                  title: t('reports.topExpenses.title'),
                  subtitle: t('reports.topExpenses.subtitle'),
                  topTotal: t('reports.topExpenses.topTotal', { count: transactions.length }),
                  noData: t('reports.topExpenses.noData'),
              }
    const currency = data?.currency
    const amountClass = type === 'income' ? 'text-success' : 'text-destructive'
    const amountPrefix = type === 'income' ? '+' : '-'

    const totalTop = useMemo(() => {
        return transactions.reduce((sum, item) => sum + item.amount, 0)
    }, [transactions])

    return (
        <Card>
            <CardHeader className="pb-2">
                <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                    <div className="min-w-0">
                        <CardTitle className="text-lg">{copy.title}</CardTitle>
                        <p className="text-sm text-muted-foreground">{copy.subtitle}</p>
                    </div>
                    {!isLoading && transactions.length > 0 && (
                        <div className="sm:text-right">
                            <p className="text-sm text-muted-foreground">{copy.topTotal}</p>
                            <p className={`text-lg font-semibold ${amountClass}`}>
                                {formatCurrency(totalTop, currency)}
                            </p>
                        </div>
                    )}
                </div>
            </CardHeader>
            <CardContent className="px-3 sm:px-6">
                {isLoading ? (
                    <div className="space-y-2">
                        {Array.from({ length: 5 }).map((_, index) => (
                            <Skeleton key={index} className="h-14" />
                        ))}
                    </div>
                ) : transactions.length === 0 ? (
                    <div className="h-[200px] flex items-center justify-center text-muted-foreground">
                        {copy.noData}
                    </div>
                ) : (
                    <div className="space-y-1">
                        {transactions.map((transaction, index) => (
                            <div
                                key={transaction.id}
                                className={cn(
                                    'group flex items-center gap-2 sm:gap-3 px-1 py-2 sm:px-2 rounded-lg',
                                    'hover:bg-muted/50 cursor-pointer transition-colors',
                                )}
                                onClick={() => navigate(`/transactions?view=${transaction.id}`)}
                            >
                                <div
                                    className={cn(
                                        'flex items-center justify-center size-6 shrink-0 rounded-full',
                                        'bg-muted text-xs',
                                        'font-medium text-muted-foreground',
                                    )}
                                >
                                    {index + 1}
                                </div>
                                <div
                                    className="flex items-center justify-center size-9 rounded-lg flex-shrink-0"
                                    style={{ backgroundColor: transaction.category?.color ?? DEFAULT_CATEGORY_CHART_COLOR }}
                                >
                                    <span className="text-lg">{transaction.category?.icon ?? '◌'}</span>
                                </div>
                                <div className="flex-1 min-w-0">
                                    <p className="font-medium text-sm truncate">
                                        {topTransactionTitle(transaction, t('reports.withoutCategory'))}
                                    </p>
                                    <p className="truncate text-xs text-muted-foreground">
                                        {[
                                            formatShortDate(transaction.date),
                                            topTransactionCategory(transaction, t),
                                            topTransactionAccount(transaction),
                                        ]
                                            .filter(Boolean)
                                            .join(' • ')}
                                    </p>
                                </div>
                                <div className="text-right flex-shrink-0">
                                    <p className={`text-sm sm:text-base font-semibold ${amountClass}`}>
                                        {amountPrefix}
                                        {formatCurrency(transaction.amount, currency)}
                                    </p>
                                </div>
                                <ChevronRight
                                    className={cn(
                                        'hidden sm:block size-4 text-muted-foreground opacity-0',
                                        'group-hover:opacity-100',
                                        'transition-opacity flex-shrink-0',
                                    )}
                                />
                            </div>
                        ))}
                    </div>
                )}
            </CardContent>
        </Card>
    )
}
