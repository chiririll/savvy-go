import { api } from './client'
import type { ReportFilters } from '@/pages/reports/types'

export interface MetricData {
    value: number
    previous: number | null
    sparkline: number[]
}

export interface OverviewMetrics {
    income: MetricData
    expenses: MetricData
    netCashFlow: MetricData
    savingsRate: MetricData
    currency: string | null
}

export type SankeyNode = { name: string } & (
    | { kind: 'account'; entity: { id: number; currencyCode: string } }
    | { kind: 'income' | 'expense'; entity: { id: number | null } }
    | { kind: 'kept' | 'fromBalance' | 'transfer-space' }
)

export interface SankeyLink {
    source: string
    target: string
    value: number
}

export interface MoneyFlowData {
    nodes: SankeyNode[]
    links: SankeyLink[]
    hasActivity: boolean
    totals: {
        income: number
        expenses: number
        savings: number
        transferred: number
    }
    currency: string | null
}

export interface ExpensePaceMonth {
    budget: number | null
    dailyExpenses: number[]
    previousMonthDailyExpenses: number[] | null
    currentDay: number | null
    daysInMonth: number
    totalSpent: number
    monthStart: string
    monthEnd: string
}

export interface ExpensePaceData {
    months: ExpensePaceMonth[]
    currency: string | null
}

export interface CategoryExpense {
    id: number
    /** On a child: its top-level parent. */
    parentId?: number
    name: string
    icon: string
    color: string | null
    /** On a parent: its whole group, subcategories included. */
    current: number
    previous: number
    /** A parent's parts, largest first; its own lines are the entry with the parent's id. */
    children?: CategoryExpense[]
}

export interface ExpensesByCategoryData {
    categories: CategoryExpense[]
    currency: string | null
}

export interface CashFlowDataPoint {
    date: string
    income: number
    expenses: number
    balance: number
    prevIncome?: number
    prevExpenses?: number
    prevBalance?: number
}

export interface CashFlowOverTimeData {
    items: CashFlowDataPoint[]
    currency: string | null
}

export type CashFlowGroupBy = 'day' | 'week' | 'month'

export interface HeatmapDataPoint {
    date: string
    value: number
    count: number
}

export interface ActivityHeatmapData {
    items: HeatmapDataPoint[]
    max: number
    currency: string | null
    window?: { start: string; end: string; selectedStart: string; selectedEnd: string }
}

// Transaction Reports (Expenses/Income)
export type ReportTransactionType = 'expense' | 'income'

export interface TransactionSummaryData {
    total: number
    previous: number | null
    avgPerDay: number
    avgPerWeek: number
    prevAvgPerDay: number | null
    prevAvgPerWeek: number | null
    daysInPeriod: number
    currency: string | null
}

export interface TransactionCategoryItem {
    id: number
    /** 0 or absent for a top-level category. */
    parentId?: number
    name: string
    icon: string
    color: string | null
    value: number
    percentage: number
}

/** A parent the items point to; it may have no lines of its own. */
export interface TransactionCategoryParent {
    id: number
    name: string
    icon: string
    color: string | null
}

export interface TransactionsByCategoryData {
    items: TransactionCategoryItem[]
    parents?: TransactionCategoryParent[]
    total: number
    currency: string | null
}

export interface TransactionDynamicsDataset {
    id: number
    name: string
    color: string | null
    data: number[]
}

export interface TransactionDynamicsData {
    dates: string[]
    datasets: TransactionDynamicsDataset[]
    currency: string | null
}

export interface TopTransactionItem {
    id: number
    description: string | null
    amount: number
    date: string
    /** The category of the largest line; null when no line has one. */
    category: {
        id: number
        name: string
        icon: string
        color: string | null
    } | null
    /** The account that moved the most. */
    account: {
        id: number
        name: string
    }
    /** How many categories the lines span and how many accounts the payments touch. */
    category_count: number
    account_count: number
}

export interface TopTransactionsData {
    items: TopTransactionItem[]
    currency: string | null
}

// Net Worth
export interface NetWorthAccount {
    id: number
    name: string
    type: string
    balance: number
    percentage: number
}

export interface NetWorthData {
    current: number
    previous: number | null
    change: number
    changePercent: number
    accounts: NetWorthAccount[]
    currency: string | null
}

export interface NetWorthHistoryData {
    dates: string[]
    values: number[]
    currency: string | null
}

function buildParams(filters: ReportFilters): Record<string, string | string[]> {
    const params: Record<string, string | string[]> = {
        period_type: filters.periodType,
        compare_with: filters.compareWith,
    }

    // Set period value based on period type
    switch (filters.periodType) {
        case 'month':
            params.period_value = filters.selectedMonth
            break
        case 'quarter':
            params.period_value = filters.selectedQuarter
            break
        case 'year':
            params.period_value = filters.selectedYear
            break
        case 'custom':
            params.start_date = filters.customStartDate
            params.end_date = filters.customEndDate
            break
    }

    // Array filters
    if (filters.accountIds.length > 0) {
        params['account_ids[]'] = filters.accountIds.map(String)
    }
    if (filters.categoryIds.length > 0) {
        params['category_ids[]'] = filters.categoryIds.map(String)
    }
    if (filters.tagIds.length > 0) {
        params['tag_ids[]'] = filters.tagIds.map(String)
    }

    return params
}

export const reportsApi = {
    getTransactionMonths: (signal: AbortSignal) =>
        api.get<string[]>('/reports/transaction-months', { signal }),
    getOverview: (filters: ReportFilters) =>
        api.get<OverviewMetrics>('/reports/overview', { params: buildParams(filters) }),

    getMoneyFlow: (filters: ReportFilters) =>
        api.get<MoneyFlowData>('/reports/money-flow', { params: buildParams(filters) }),

    getExpensePace: (filters: ReportFilters) =>
        api.get<ExpensePaceData>('/reports/expense-pace', { params: buildParams(filters) }),

    getExpensesByCategory: (filters: ReportFilters) =>
        api.get<ExpensesByCategoryData>('/reports/expenses-by-category', { params: buildParams(filters) }),

    getCashFlowOverTime: (filters: ReportFilters, groupBy: CashFlowGroupBy = 'day') =>
        api.get<CashFlowOverTimeData>('/reports/cash-flow-over-time', {
            params: { ...buildParams(filters), group_by: groupBy }
        }),

    getActivityHeatmap: (filters: ReportFilters) =>
        api.get<ActivityHeatmapData>('/reports/activity-heatmap', { params: { ...buildParams(filters), year_context: 'true' } }),

    // Transaction Reports (Expenses/Income)
    getTransactionSummary: (filters: ReportFilters, type: ReportTransactionType) =>
        api.get<TransactionSummaryData>('/reports/transactions/summary', {
            params: { ...buildParams(filters), type }
        }),

    getTransactionsByCategory: (filters: ReportFilters, type: ReportTransactionType) =>
        api.get<TransactionsByCategoryData>('/reports/transactions/by-category', {
            params: { ...buildParams(filters), type }
        }),

    getTransactionDynamics: (filters: ReportFilters, type: ReportTransactionType, groupBy: CashFlowGroupBy = 'day') =>
        api.get<TransactionDynamicsData>('/reports/transactions/dynamics', {
            params: { ...buildParams(filters), type, group_by: groupBy }
        }),

    getTopTransactions: (filters: ReportFilters, type: ReportTransactionType, limit: number = 10) =>
        api.get<TopTransactionsData>('/reports/transactions/top', {
            params: { ...buildParams(filters), type, limit }
        }),

    // Net Worth
    getNetWorth: (filters: ReportFilters) =>
        api.get<NetWorthData>('/reports/net-worth', { params: buildParams(filters) }),

    getNetWorthHistory: (filters: ReportFilters, groupBy: CashFlowGroupBy = 'day') =>
        api.get<NetWorthHistoryData>('/reports/net-worth-history', {
            params: { ...buildParams(filters), group_by: groupBy }
        }),
}
