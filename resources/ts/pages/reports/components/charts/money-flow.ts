import type { SankeyLink, SankeyNode } from '@/api/reports'
import { serializeTransactionFilters } from '@/hooks/use-transaction-list-filters'
import { addDaysLocal, formatDateLocal } from '@/lib/format/dates'
import { escapeHtml } from '@/lib/format/html'
import { localizeDefaultName } from '@/lib/format/localized-name'
import { currencyTone } from '@/lib/ui/currency-colors'
import type { ReportFilters } from '../../types'

const displayName = (name: string) => name.replace(/\u200b+$/, '')

type FlowLabelNode = Pick<SankeyNode, 'name'> & Partial<Pick<SankeyNode, 'kind' | 'entityId'>>

function flowNodeKind(node?: FlowLabelNode): SankeyNode['kind'] | undefined {
    // Reserved graph IDs also identify synthetic nodes in responses without kind metadata.
    if (node?.kind === undefined && node?.entityId == null) {
        if (node?.name === '__kept__') return 'kept'
        if (node?.name === '__from_balance__') return 'fromBalance'
    }
    return node?.kind
}

export function flowNodeLabel(node: FlowLabelNode, t: (key: string) => string): string {
    const name = displayName(node.name)
    const kind = flowNodeKind(node)
    if (kind === 'kept') return t('reports.moneyFlow.kept')
    if (kind === 'fromBalance') return t('reports.moneyFlow.fromBalance')
    if (kind === 'income' || kind === 'expense') {
        if (node.entityId === null && name === '__uncategorised__') return t('reports.moneyFlow.uncategorised')
        return localizeDefaultName(name)
    }
    return name
}

export function flowNodeColor(node: SankeyNode): string {
    if (node.kind === 'account' && node.currencyCode) return currencyTone(node.currencyCode).chartColor
    return node.itemStyle?.color || '#64748b'
}

type BalanceDelta = { kind: 'kept' | 'fromBalance'; value: number }

export function flowAccountDeltas(nodes: ReadonlyMap<string, SankeyNode>, links: SankeyLink[]) {
    const deltas = new Map<string, BalanceDelta[]>()
    const add = (account: string, delta: BalanceDelta) => {
        const accountDeltas = deltas.get(account) ?? []
        accountDeltas.push(delta)
        deltas.set(account, accountDeltas)
    }
    for (const { source, target, value } of links) {
        if (value <= 0) continue
        const from = flowNodeKind(nodes.get(source))
        const to = flowNodeKind(nodes.get(target))
        if (from === 'account' && to === 'kept') add(source, { kind: 'kept', value })
        if (from === 'fromBalance' && to === 'account') add(target, { kind: 'fromBalance', value })
    }
    return deltas
}

export function flowTooltipFormatter(
    nodes: ReadonlyMap<string, SankeyNode>,
    deltas: ReadonlyMap<string, BalanceDelta[]>,
    fmt: (value: number) => string,
    t: (key: string) => string,
) {
    const kindLabels = {
        income: t('reports.moneyFlow.kinds.income'),
        account: t('reports.moneyFlow.kinds.account'),
        expense: t('reports.moneyFlow.kinds.expense'),
        kept: t('reports.moneyFlow.kinds.kept'),
        fromBalance: t('reports.moneyFlow.kinds.fromBalance'),
        'transfer-space': t('reports.moneyFlow.kinds.transferSpace'),
    }
    const escapedLabel = (name: string) => {
        const node = nodes.get(name)
        return escapeHtml(node ? flowNodeLabel(node, t) : name)
    }

    return ({ data: item, value }: { data: Partial<SankeyLink> & { name?: string }; value?: number }) => {
        if (item.source !== undefined && item.target !== undefined) {
            const amount = escapeHtml(fmt(item.value ?? 0))
            return `${escapedLabel(item.source)} → ${escapedLabel(item.target)}<br/><strong>${amount}</strong>`
        }
        const node = nodes.get(item.name ?? '')
        if (!node) return ''
        const kind = flowNodeKind(node)
        const heading = kind ? `${escapeHtml(kindLabels[kind])}<br/>` : ''
        const amount = escapeHtml(fmt(value ?? item.value ?? 0))
        const balance = deltas.get(node.name)?.map(({ kind, value }) => {
            const caption = kind === 'kept' ? t('reports.moneyFlow.kept') : t('reports.moneyFlow.fromBalance')
            return `<br/>${escapeHtml(caption)}: ${escapeHtml(fmt(value))}`
        }).join('') ?? ''
        return `${heading}${escapedLabel(node.name)}: <strong>${amount}</strong>${balance}`
    }
}

export function flowTransactionsHref(
    link: Pick<SankeyLink, 'source' | 'target'>,
    nodes: ReadonlyMap<string, SankeyNode>,
    filters: ReportFilters,
): string | null {
    const from = nodes.get(link.source)
    const to = nodes.get(link.target)
    if (!from || !to) return null

    const scope = { ...flowPeriodDates(filters), tagIds: filters.tagIds, accountIds: filters.accountIds }
    if (from.kind === 'account' && to.kind === 'account' && from.entityId !== null && to.entityId !== null) {
        return serializeTransactionFilters('/transactions', {
            ...scope, type: 'transfer', fromAccountId: from.entityId, toAccountId: to.entityId,
        })
    }

    const isIncome = from.kind === 'income' && to.kind === 'account'
    const isSpending = from.kind === 'account' && to.kind === 'expense'
    if (!isIncome && !isSpending) return null

    const account = isIncome ? to : from
    const category = isIncome ? from : to
    if (account.entityId === null) return null

    return serializeTransactionFilters('/transactions', {
        ...scope,
        reportCategoryIds: filters.categoryIds,
        type: isIncome ? 'income' : 'expense',
        ...(isIncome ? { toAccountId: account.entityId } : { fromAccountId: account.entityId, includeTransferFees: true }),
        ...(category.entityId === null
            ? { uncategorised: true }
            : { categoryIds: [category.entityId], includeSubcategories: isSpending || null }),
    })
}

function flowPeriodDates(filters: ReportFilters, now = new Date()): { startDate: string; endDate: string } {
    const range = (start: Date, end: Date) => ({ startDate: formatDateLocal(start), endDate: formatDateLocal(end) })
    const year = now.getFullYear()
    const month = now.getMonth()
    switch (filters.periodType) {
        case 'custom':
            if (filters.customStartDate && filters.customEndDate) {
                return { startDate: filters.customStartDate, endDate: filters.customEndDate }
            }
            break
        case 'month': {
            const [y, m] = filters.selectedMonth.split('-').map(Number)
            const startMonth = m >= 1 && m <= 12 && y ? m - 1 : month
            const startYear = m >= 1 && m <= 12 && y ? y : year
            return range(new Date(startYear, startMonth, 1), new Date(startYear, startMonth + 1, 0))
        }
        case 'quarter': {
            const [y, q] = filters.selectedQuarter.split('-Q').map(Number)
            const valid = y && q >= 1 && q <= 4
            const startMonth = valid ? (q - 1) * 3 : Math.floor(month / 3) * 3
            const startYear = valid ? y : year
            return range(new Date(startYear, startMonth, 1), new Date(startYear, startMonth + 3, 0))
        }
        case 'year': {
            const y = Number(filters.selectedYear) || year
            return range(new Date(y, 0, 1), new Date(y, 11, 31))
        }
        case 'ytd':
            return range(new Date(year, 0, 1), now)
    }
    return { startDate: addDaysLocal(now, -29), endDate: formatDateLocal(now) }
}
