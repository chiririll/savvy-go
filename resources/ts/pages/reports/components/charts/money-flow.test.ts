import { describe, expect, it, vi } from 'vitest'
import type { SankeyNode } from '@/api/reports'
import { currencyTone } from '@/lib/ui/currency-colors'
import { DEFAULT_FILTERS } from '../../types'
import { flowAccountDeltas, flowNodeColor, flowNodeLabel, flowTooltipFormatter, flowTransactionsHref } from './money-flow'

const account = (name: string, id: number, currencyCode = 'USD') => ({ name, kind: 'account' as const, entity: { id, currencyCode } })
const node = (name: string, kind: Exclude<SankeyNode['kind'], 'account'>, id: number | null = null): SankeyNode => (
    kind === 'income' || kind === 'expense' ? { name, kind, entity: { id } } : { name, kind }
)
const bank = account('Bank', 13, 'usd')
const cash = account('Cash', 15, 'EUR')
const income = node('Bank\u200b', 'income', 8)
const expense = node('Cash\u200b', 'expense', 9)
const uncategorised = node('__uncategorised__\u200b', 'expense')
const kept = node('__kept__', 'kept')
const fromBalance = node('__from_balance__', 'fromBalance')
const nodes = new Map([bank, cash, income, expense, uncategorised, kept, fromBalance].map((n) => [n.name, n]))
const link = (source: SankeyNode, target: SankeyNode, value = 1) => ({ source: source.name, target: target.name, value })
const filters = { ...DEFAULT_FILTERS, periodType: 'month' as const, selectedMonth: '2024-02', tagIds: [7], accountIds: [11, 13] }
const params = (source: SankeyNode, target: SankeyNode, scope: Parameters<typeof flowTransactionsHref>[2] = filters) =>
    Object.fromEntries(new URL(flowTransactionsHref(link(source, target), nodes, scope)!, 'http://localhost').searchParams)

describe('money flow', () => {
    it('colors accounts using the Currencies palette and preserves category colors', () => {
        const usd = currencyTone('USD')
        const eur = currencyTone('EUR')
        expect(usd.iconClassName).toContain('text-success')
        expect(eur.iconClassName).toContain('text-info')
        const categoryColors = new Map([[9, '#445566']])
        expect(flowNodeColor(bank, categoryColors)).toBe(usd.chartColor)
        expect(flowNodeColor(cash, categoryColors)).toBe(eur.chartColor)
        expect(flowNodeColor(account('Other', 10, 'XTS'), categoryColors)).toBe(currencyTone('xts').chartColor)
        expect(usd.chartColor).not.toBe(eur.chartColor)
        expect(flowNodeColor(expense, categoryColors)).toBe('#445566')
        expect(flowNodeColor(expense, new Map())).toBe(flowNodeColor(uncategorised, categoryColors))
        expect(flowNodeColor(kept, categoryColors)).not.toBe(flowNodeColor(fromBalance, categoryColors))
    })
    it('localizes reserved labels without changing distinct node IDs', () => {
        expect(flowNodeLabel(uncategorised, (key) => key)).toBe('reports.moneyFlow.uncategorised')
        expect(flowNodeLabel(kept, (key) => key)).toBe('reports.moneyFlow.kept')
        expect(flowNodeLabel(bank, (key) => key)).toBe(flowNodeLabel(income, (key) => key))
        expect(bank.name).not.toBe(income.name)
    })

    it('localizes reserved balance names without kind metadata but preserves real entity names', () => {
        const t = (key: string) => key
        expect(flowNodeLabel({ name: '__kept__' }, t)).toBe('reports.moneyFlow.kept')
        expect(flowNodeLabel({ name: '__from_balance__' }, t)).toBe('reports.moneyFlow.fromBalance')
        expect(flowNodeLabel(account('__kept__\u200b', 31), t)).toBe('__kept__')
    })

    it('extracts account deltas from balance links, not transfer volume', () => {
        const deltas = flowAccountDeltas(nodes, [link(fromBalance, bank, 40), link(bank, cash, 100), link(cash, kept, 10)])
        expect(deltas.get(bank.name)).toEqual([{ kind: 'fromBalance', value: 40 }])
        expect(deltas.get(cash.name)).toEqual([{ kind: 'kept', value: 10 }])
    })

    it('matches income by receiving account and category ID', () => {
        expect(params(income, bank)).toEqual({
            type: 'income', toAccountId: '13', categoryIds: '8',
            startDate: '2024-02-01', endDate: '2024-02-29', tagIds: '7', accountIds: '11,13',
        })
    })

    it('matches spending and transfer commissions by paying account and rolled-up category', () => {
        expect(params(bank, expense)).toMatchObject({
            type: 'expense', fromAccountId: '13', categoryIds: '9', includeSubcategories: 'true', includeTransferFees: 'true',
        })
        const query = params(bank, uncategorised)
        expect(query).toMatchObject({ fromAccountId: '13', uncategorised: 'true', includeTransferFees: 'true' })
        expect(query).not.toHaveProperty('categoryIds')
    })

    it('keeps the original category selection separate from the clicked rollup', () => {
        const scope = { ...filters, categoryIds: [10, 12] }
        expect(params(bank, expense, scope)).toMatchObject({
            categoryIds: '9', includeSubcategories: 'true', reportCategoryIds: '10,12',
        })
        expect(params(income, bank, { ...filters, categoryIds: [8, 10] })).toMatchObject({
            categoryIds: '8', reportCategoryIds: '8,10',
        })
        const transfer = params(bank, cash, scope)
        expect(transfer).toMatchObject({ tagIds: '7', accountIds: '11,13' })
        expect(transfer).not.toHaveProperty('reportCategoryIds')
    })

    it('keeps inclusive custom dates and resolves the last 30 days including today', () => {
        expect(params(bank, expense, {
            ...filters, periodType: 'custom', customStartDate: '2024-01-20', customEndDate: '2024-02-14',
        })).toMatchObject({ startDate: '2024-01-20', endDate: '2024-02-14' })
        try {
            vi.setSystemTime(new Date(2024, 2, 1, 12))
            expect(params(bank, cash, { ...filters, periodType: 'last_30_days' }))
                .toMatchObject({ startDate: '2024-02-01', endDate: '2024-03-01' })
        } finally {
            vi.useRealTimers()
        }
    })

    it('escapes node names and link endpoints in HTML tooltips', () => {
        const named = account('<Card & Cash>', 31)
        const category = node('"Daily" <Food>', 'expense', 32)
        const lookup = new Map([named, category].map((entry) => [entry.name, entry]))
        const tooltip = flowTooltipFormatter(lookup, new Map(), String, (key) => key)
        expect(tooltip({ data: named, value: 4 })).toContain('&lt;Card &amp; Cash&gt;: <strong>4</strong>')
        expect(tooltip({ data: link(named, category, 4) })).toBe(
            '&lt;Card &amp; Cash&gt; → &quot;Daily&quot; &lt;Food&gt;<br/><strong>4</strong>',
        )
    })

    it('matches transfers in the displayed direction and skips synthetic and cross-space links', () => {
        expect(params(bank, cash)).toMatchObject({ type: 'transfer', fromAccountId: '13', toAccountId: '15' })
        expect(params(cash, bank)).toMatchObject({ type: 'transfer', fromAccountId: '15', toAccountId: '13' })
        expect(flowTransactionsHref(link(cash, kept), nodes, filters)).toBeNull()
        expect(flowTransactionsHref(link(fromBalance, bank), nodes, filters)).toBeNull()
        const other = node('Other space', 'transfer-space')
        expect(flowTransactionsHref(link(bank, other), new Map([...nodes, [other.name, other]]), filters)).toBeNull()
    })
})
