import {
    createSerializer, useQueryStates, parseAsInteger, parseAsString, parseAsArrayOf, parseAsStringLiteral, parseAsBoolean,
    type inferParserType,
} from 'nuqs'
import { toggleIdInArray } from '@/lib/utils'
import type { TransactionFilters } from '@/types'
import type { ParsedSearch } from '@/lib/transaction/display/transaction-search'

export const transactionSearchParams = {
    type: parseAsStringLiteral(['income', 'expense', 'transfer'] as const),
    sortBy: parseAsStringLiteral(['date', 'amount'] as const).withDefault('date'),
    sortDir: parseAsStringLiteral(['asc', 'desc'] as const),
    page: parseAsInteger.withDefault(1),
    categoryIds: parseAsArrayOf(parseAsInteger).withDefault([]),
    reportCategoryIds: parseAsArrayOf(parseAsInteger).withDefault([]),
    tagIds: parseAsArrayOf(parseAsInteger).withDefault([]),
    startDate: parseAsString,
    endDate: parseAsString,
    status: parseAsStringLiteral(['pending'] as const),
    q: parseAsString,
    accountIds: parseAsArrayOf(parseAsInteger).withDefault([]),
    fromAccountId: parseAsInteger,
    toAccountId: parseAsInteger,
    includeSubcategories: parseAsBoolean,
    uncategorised: parseAsBoolean,
    includeTransferFees: parseAsBoolean,
    currency: parseAsArrayOf(parseAsString).withDefault([]),
}

export const serializeTransactionFilters = createSerializer(transactionSearchParams)

/** The list page URL showing the given search: what the palette applies. */
export function transactionSearchHref(search: ParsedSearch): string {
    return serializeTransactionFilters('/transactions', {
        q: search.q || null,
        type: search.type,
        accountIds: search.accountIds.length ? search.accountIds : null,
        currency: search.currency.length ? search.currency : null,
        categoryIds: search.categoryIds.length ? search.categoryIds : null,
        tagIds: search.tagIds.length ? search.tagIds : null,
    })
}

function toApiFilters(params: inferParserType<typeof transactionSearchParams>, sortDir: 'asc' | 'desc'): TransactionFilters {
    return {
        per_page: 20,
        page: params.page,
        type: params.type ?? undefined,
        sort_by: params.sortBy,
        sort_direction: sortDir,
        category_ids: params.categoryIds.length > 0 ? params.categoryIds : undefined,
        report_category_ids: params.reportCategoryIds.length > 0 ? params.reportCategoryIds : undefined,
        tag_ids: params.tagIds.length > 0 ? params.tagIds : undefined,
        start_date: params.startDate ?? undefined,
        end_date: params.endDate ?? undefined,
        status: params.status ?? 'confirmed',
        account_ids: params.accountIds.length > 0 ? params.accountIds : undefined,
        from_account_id: params.fromAccountId ?? undefined,
        to_account_id: params.toAccountId ?? undefined,
        include_subcategories: params.includeSubcategories || undefined,
        uncategorised: params.uncategorised || undefined,
        include_transfer_fees: params.type === 'expense' && params.includeTransferFees ? true : undefined,
        currency: params.currency.length > 0 ? params.currency : undefined,
        q: params.q ?? undefined,
    }
}

export function useTransactionListFilters() {
    const [params, setParams] = useQueryStates(transactionSearchParams)
    const sortDir = params.sortDir
        ?? (params.status === 'pending' && params.sortBy === 'date' ? 'asc' : 'desc')
    const filters = toApiFilters(params, sortDir)

    const activeFiltersCount = [
        params.q,
        params.accountIds.length > 0 || params.fromAccountId || params.toAccountId,
        params.currency.length > 0,
        params.categoryIds.length > 0 || params.reportCategoryIds.length > 0 || params.uncategorised,
        filters.include_transfer_fees,
        params.tagIds.length > 0,
        params.startDate,
        params.endDate,
    ].filter(Boolean).length

    return {
        params: { ...params, sortDir },
        filters,
        activeFiltersCount,
        setPage: (page: number) => setParams({ page }),
        setType: (type: 'income' | 'expense' | 'transfer' | null) => setParams({
            type, fromAccountId: null, toAccountId: null, includeTransferFees: null, reportCategoryIds: null, page: 1,
        }),
        setStatus: (status: 'pending' | null) => setParams({
            status,
            page: 1,
            ...(params.sortBy === 'date' ? { sortDir: null } : {}),
        }),
        setSort: (sortBy: 'date' | 'amount', sortDir: 'asc' | 'desc') =>
            setParams({ sortBy, sortDir, page: 1 }),
        setDateRange: (field: 'startDate' | 'endDate', value: string) =>
            setParams({ [field]: value || null, page: 1 }),
        toggleCategory: (id: number) => {
            const next = toggleIdInArray(params.categoryIds, id)
            setParams({ categoryIds: next.length ? next : null, uncategorised: null, page: 1 })
        },
        toggleTag: (id: number) => {
            const next = toggleIdInArray(params.tagIds, id)
            setParams({ tagIds: next.length ? next : null, page: 1 })
        },
        setQuery: (q: string) => setParams({ q: q.trim() || null, page: 1 }),
        toggleAccount: (id: number) => {
            const next = toggleIdInArray(params.accountIds, id)
            setParams({ accountIds: next.length ? next : null, page: 1 })
        },
        toggleCurrency: (code: string) => {
            const next = params.currency.includes(code)
                ? params.currency.filter((item) => item !== code)
                : [...params.currency, code]
            setParams({ currency: next.length ? next : null, page: 1 })
        },
        clearFilters: () => setParams({
            q: null,
            accountIds: null,
            fromAccountId: null,
            toAccountId: null,
            includeSubcategories: null,
            uncategorised: null,
            includeTransferFees: null,
            currency: null,
            categoryIds: null,
            reportCategoryIds: null,
            tagIds: null,
            startDate: null,
            endDate: null,
            page: 1,
        }),
    }
}

export type TransactionListFilters = ReturnType<typeof useTransactionListFilters>
