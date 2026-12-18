import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import { Plus } from 'lucide-react'
import { Page, PageHeader, useNegativeBalanceConfirm } from '@/components/shared'
import { Button } from '@/components/ui/button'
import {
    ApplyDeferredDateDialog,
    TransactionFiltersPanel,
    TransactionList,
    filterDaysByAccounts,
    loadedRange,
    reconciliationRange,
    TransactionsListFooter,
    UpcomingPendingStrip,
    useApplyDeferred,
    useTransactionDeepLink,
} from '@/components/features/transactions'
import {
    useInfiniteTransactions,
    useTransactions,
    useDeleteTransaction,
    useDuplicateTransaction,
    useSkipTransaction,
    useReorderTransactions,
    useAccounts,
    useCategories,
    useCurrencies,
    useTags,
    useTransactionDayTotals,
    useTransactionListFilters,
    useReconciliationDays,
    useDeleteReconciliation,
} from '@/hooks'
import { useReadOnly } from '@/components/providers/ReadOnlyProvider'
import { warningsForConfirmedDuplicate } from '@/lib/transaction/money/negative-balance'
import { addDaysLocal, cn } from '@/lib/utils'

export default function TransactionsPage() {
    const { t } = useTranslation('pages')
    const list = useTransactionListFilters()
    const {
        transactions,
        meta,
        isLoading,
        isError,
        isFetchingNextPage,
        isFetchNextPageError,
        hasNextPage,
        fetchNextPage,
        refetch,
    } = useInfiniteTransactions(list.filters)
    const days = useMemo(
        () => [...new Set(transactions.flatMap((item) => (item.date ? [item.date] : [])))],
        [transactions],
    )
    const { data: dayTotals } = useTransactionDayTotals(list.filters, days)
    const range = useMemo(() => loadedRange(days.map((date) => ({ date }))), [days])
    const reconciliationSpan = useMemo(
        () => reconciliationRange(range, list.params.sortDir !== 'asc', Boolean(hasNextPage)),
        [range, list.params.sortDir, hasNextPage],
    )
    const showReconciliations = list.params.status !== 'pending' && list.params.sortBy === 'date'
    const { data: reconciliationDays } = useReconciliationDays(
        { start_date: reconciliationSpan.start, end_date: reconciliationSpan.end },
        showReconciliations && !isLoading,
    )
    const deleteReconciliation = useDeleteReconciliation()
    const { data: upcomingPending } = useTransactions({
        status: 'pending',
        end_date: addDaysLocal(new Date(), 7),
        sort_by: 'date',
        sort_direction: 'asc',
        per_page: 20,
    })
    const deleteTransaction = useDeleteTransaction()
    const duplicateTransaction = useDuplicateTransaction()
    const skipTransaction = useSkipTransaction()
    const reorder = useReorderTransactions()
    const { data: categories } = useCategories()
    const { data: tags } = useTags()
    const { data: accounts } = useAccounts({ exclude_debts: true })
    const { data: currencies } = useCurrencies()
    const baseCurrency = currencies?.find((currency) => currency.isBase)
    const shownReconciliations = useMemo(
        () => filterDaysByAccounts(reconciliationDays ?? [], list.params.accountIds, baseCurrency?.decimals ?? 2),
        [reconciliationDays, list.params.accountIds, baseCurrency?.decimals],
    )
    const isReadOnly = useReadOnly()
    const { openCreate, openEdit, openView } = useTransactionDeepLink(transactions)
    const { startApplying, dialogProps: applyDialog } = useApplyDeferred()
    const { confirmIfNeeded, dialog: negativeBalanceDialog } = useNegativeBalanceConfirm<number>()
    const loadedCount = transactions.length
    const total = meta?.total
    const showListError = isError && loadedCount === 0 && !isLoading

    const handleCreate = () => {
        openCreate(list.params.type ? { type: list.params.type } : undefined)
    }

    const highlight = upcomingPending?.data ?? []
    const showHighlightColumn = highlight.length > 0
    const showHighlightItems = showHighlightColumn && !list.params.status

    return (
        <Page title={t('transactions.title')}>
            <PageHeader
                title={t('transactions.title')}
                description={t('transactions.description')}
                onCreateClick={isReadOnly ? undefined : handleCreate}
                createLabel={t('transactions.create')}
            />

            <div
                className={cn(
                    'mx-auto grid w-full max-w-[800px] gap-4',
                    showHighlightColumn && 'lg:max-w-[1144px] lg:grid-cols-[minmax(0,800px)_320px] lg:justify-center',
                )}
            >
                {showHighlightColumn && (
                    <div className="min-w-0 lg:col-start-2 lg:row-start-1">
                        {showHighlightItems && (
                            <UpcomingPendingStrip
                                transactions={highlight}
                                isReadOnly={isReadOnly}
                                onConfirm={startApplying}
                                onSkip={(id) => skipTransaction.mutate(id)}
                            />
                        )}
                    </div>
                )}

                <div className="min-w-0 lg:col-start-1 lg:row-start-1">
                    <TransactionFiltersPanel
                        list={list}
                        categories={categories}
                        tags={tags}
                        accounts={accounts}
                        currencies={currencies}
                    />

                    {showListError ? (
                        <div className="rounded-lg border py-16 text-center">
                            <p className="text-sm text-muted-foreground">{t('common:errors.somethingWrong')}</p>
                            <Button
                                variant="outline"
                                className="mt-4"
                                onClick={() => {
                                    void refetch()
                                }}
                            >
                                {t('common:actions.retry')}
                            </Button>
                        </div>
                    ) : (
                        <>
                            <TransactionList
                                transactions={transactions}
                                grouped={list.params.sortBy === 'date'}
                                dayTotals={dayTotals}
                                reconciliationDays={showReconciliations ? shownReconciliations : undefined}
                                reconciliationRange={reconciliationSpan}
                                sortDirection={list.params.sortDir}
                                accounts={accounts}
                                baseCurrency={baseCurrency?.code}
                                onDeleteReconciliation={(id) => deleteReconciliation.mutate(id)}
                                isLoading={isLoading}
                                emptyTitle={
                                    list.params.status === 'pending'
                                        ? t('transactions.emptyPendingTitle')
                                        : t('transactions.emptyTitle')
                                }
                                emptyDescription={
                                    list.params.status === 'pending'
                                        ? t('transactions.emptyPendingDescription')
                                        : t('transactions.emptyDescription')
                                }
                                emptyAction={
                                    !isReadOnly ? (
                                        <Button onClick={handleCreate}>
                                            <Plus className="size-4" />
                                            {t('transactions.create')}
                                        </Button>
                                    ) : undefined
                                }
                                onDelete={(id) => deleteTransaction.mutate(id)}
                                onDuplicate={(id) => {
                                    const transaction = transactions.find((item) => item.id === id)
                                    confirmIfNeeded(
                                        id,
                                        transaction ? warningsForConfirmedDuplicate(transaction) : [],
                                        (payload) => duplicateTransaction.mutate(payload),
                                    )
                                }}
                                onConfirm={startApplying}
                                onSkip={(id) => skipTransaction.mutate(id)}
                                onEdit={openEdit}
                                onOpen={openView}
                                isReadOnly={isReadOnly}
                                onReorder={(date, shownIds) =>
                                    reorder.mutate({
                                        date: date.slice(0, 10),
                                        shownIds,
                                        direction: list.params.sortDir,
                                    })
                                }
                            />

                            {loadedCount > 0 && (
                                <TransactionsListFooter
                                    loadedCount={loadedCount}
                                    total={total}
                                    lastPage={meta?.last_page}
                                    hasNextPage={Boolean(hasNextPage)}
                                    isFetchingNextPage={isFetchingNextPage}
                                    isFetchNextPageError={isFetchNextPageError}
                                    onLoadMore={() => {
                                        void fetchNextPage()
                                    }}
                                />
                            )}
                        </>
                    )}
                </div>
            </div>

            {negativeBalanceDialog}

            <ApplyDeferredDateDialog {...applyDialog} />
        </Page>
    )
}
