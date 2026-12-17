import type { Meta, StoryObj } from '@storybook/react-vite'
import { getInstanceByDom } from 'echarts/core'
import { expect, waitFor, within } from 'storybook/test'

import type { MoneyFlowData, SankeyNode } from '@/api/reports'
import { fail, hang, reply } from '@/test/api-mocks'
import { currencies } from '@/test/fixtures'
import { useCurrenciesStore } from '@/stores/currencies'
import { formatCurrency } from '@/lib/utils'

import { DEFAULT_FILTERS } from '../../types'
import { chartText, expectChartDrawn } from '../../story-fixtures'
import { SankeyDiagram } from './SankeyDiagram'

const colors = {
    income: '#16a34a', expense: '#f97316',
    kept: '#8b5cf6', fromBalance: '#64748b', 'transfer-space': '#0e7490',
}
const node = (name: string, kind: SankeyNode['kind'], entityId: number | null = null, code = 'USD'): SankeyNode => ({
    name, kind, entityId,
    currencyCode: kind === 'account' ? code : null,
    itemStyle: kind === 'account' ? null : { color: colors[kind] },
})
const link = (source: string, target: string, value: number) => ({ source, target, value })
const flow = (currency: string): MoneyFlowData => ({
    hasActivity: true,
    nodes: [
        node('Salary', 'income', 1), node('Freelance', 'income', 2),
        node('Card', 'account', 1), node('Cash', 'account', 2), node('Savings', 'account', 3, 'EUR'),
        node('Groceries', 'expense', 3), node('Rent', 'expense', 4), node('Cafe', 'expense', 5), node('__kept__', 'kept'),
    ],
    links: [
        link('Salary', 'Card', 2000), link('Freelance', 'Cash', 500), link('Card', 'Savings', 600),
        link('Card', 'Rent', 800), link('Card', 'Groceries', 300), link('Cash', 'Groceries', 150), link('Cash', 'Cafe', 100),
        link('Card', '__kept__', 300), link('Cash', '__kept__', 250), link('Savings', '__kept__', 600),
    ],
    totals: { income: 2500, expenses: 1350, savings: 1150, transferred: 600 },
    currency,
})

const empty: MoneyFlowData = {
    nodes: [], links: [], hasActivity: false, currency: 'USD', totals: { income: 0, expenses: 0, savings: 0, transferred: 0 },
}
const moneyFlow = (data: MoneyFlowData) => reply('get', '/reports/money-flow', data)

const meta = {
    title: 'pages/reports/SankeyDiagram',
    component: SankeyDiagram,
    parameters: { layout: 'padded' },
    args: { filters: DEFAULT_FILTERS },
    beforeEach: ({ msw }) => {
        useCurrenciesStore.getState().setAll(currencies)
        msw.use(moneyFlow(flow('USD')))
    },
} satisfies Meta<typeof SankeyDiagram>

export default meta
type Story = StoryObj<typeof meta>

export const Default: Story = {
    play: async ({ canvasElement }) => {
        await expect(await within(canvasElement).findByText('Money flow')).toBeVisible()
        await expectChartDrawn(canvasElement)
        await waitFor(() => {
            const text = chartText(canvasElement)
            expect(text).toContain('Groceries')
            expect(text).toContain('Kept')
            expect(text).not.toContain('__kept__')
            expect(text).not.toContain(formatCurrency(300, 'USD'))
        })
    },
}

async function expectCardTooltip(canvas: HTMLElement, currency: string) {
    await expectChartDrawn(canvas)
    const chart = canvas.querySelector<HTMLElement>('[_echarts_instance_]')!
    const cardIndex = flow(currency).nodes.findIndex((n) => n.name === 'Card')
    getInstanceByDom(chart)!.dispatchAction({ type: 'showTip', seriesIndex: 0, dataIndex: cardIndex })
    const keptAmount = formatCurrency(300, currency)
    await waitFor(() => expect(chartText(canvas)).toContain(`Kept: ${keptAmount}`))
    expect(chart.querySelector('svg')?.textContent).not.toContain(keptAmount)
}

export const InYen: Story = {
    beforeEach: ({ msw }) => msw.use(moneyFlow(flow('JPY'))),
    play: ({ canvasElement }) => expectCardTooltip(canvasElement, 'JPY'),
}

export const InDinar: Story = {
    beforeEach: ({ msw }) => msw.use(moneyFlow(flow('KWD'))),
    play: ({ canvasElement }) => expectCardTooltip(canvasElement, 'KWD'),
}

const expenseOnly: MoneyFlowData = {
    hasActivity: true,
    nodes: [node('__from_balance__', 'fromBalance'), node('Card', 'account', 1), node('Rent', 'expense', 4)],
    links: [link('__from_balance__', 'Card', 800), link('Card', 'Rent', 800)],
    totals: { ...empty.totals, expenses: 800, savings: -800 },
    currency: 'USD',
}

export const ExpenseOnly: Story = {
    beforeEach: ({ msw }) => msw.use(moneyFlow(expenseOnly)),
    play: async ({ canvasElement }) => {
        await expectChartDrawn(canvasElement)
        await waitFor(() => {
            const text = chartText(canvasElement)
            expect(text).toContain('From balance')
            expect(text).not.toContain('__from_balance__')
            expect(text).not.toContain(formatCurrency(800, 'USD'))
        })
    },
}

export const Deficit: Story = {
    beforeEach: ({ msw }) => msw.use(moneyFlow({
        ...expenseOnly,
        nodes: [node('Salary', 'income', 1), ...expenseOnly.nodes],
        links: [link('Salary', 'Card', 600), link('__from_balance__', 'Card', 200), link('Card', 'Rent', 800)],
        totals: { ...expenseOnly.totals, income: 600, savings: -200 },
    })),
    play: async ({ canvasElement }) => {
        await expectChartDrawn(canvasElement)
        await waitFor(() => expect(chartText(canvasElement)).toContain('Salary'))
        expect(chartText(canvasElement)).not.toContain(formatCurrency(200, 'USD'))
    },
}

// A 500 transfer Card → Savings and 300 back are drawn as one 200 link.
const nettedCycle: MoneyFlowData = {
    hasActivity: true,
    nodes: [node('__from_balance__', 'fromBalance'), node('Card', 'account', 1), node('Savings', 'account', 3), node('__kept__', 'kept')],
    links: [link('__from_balance__', 'Card', 200), link('Card', 'Savings', 200), link('Savings', '__kept__', 200)],
    totals: { ...empty.totals, transferred: 200 },
    currency: 'USD',
}

export const NettedCycle: Story = {
    beforeEach: ({ msw }) => msw.use(moneyFlow(nettedCycle)),
    play: async ({ canvasElement }) => {
        await expectChartDrawn(canvasElement)
        await waitFor(() => {
            const text = chartText(canvasElement)
            expect(text).toContain('From balance')
            expect(text).toContain('Kept')
            expect(text).not.toContain(formatCurrency(200, 'USD'))
        })
    },
}

export const BalanceLabelsInRussian: Story = {
    globals: { locale: 'ru' },
    beforeEach: ({ msw }) => msw.use(reply('get', '/reports/money-flow', {
        ...nettedCycle,
        nodes: nettedCycle.nodes.map((n) => n.entityId === null ? { ...n, kind: undefined } : n),
    })),
    play: async ({ canvasElement }) => {
        await expectChartDrawn(canvasElement)
        await waitFor(() => {
            const text = chartText(canvasElement)
            expect(text).toContain('Из остатка')
            expect(text).toContain('Осталось')
            expect(text).not.toMatch(/__from_balance__|__kept__/)
        })
    },
}

export const Empty: Story = {
    beforeEach: ({ msw }) => msw.use(moneyFlow(empty)),
    play: async ({ canvasElement }) => {
        await expect(await within(canvasElement).findByText(/no data/i)).toBeVisible()
    },
}

// Equal transfers in opposite directions leave no links and zero net totals.
export const FullyNetted: Story = {
    beforeEach: ({ msw }) => msw.use(moneyFlow({ ...empty, hasActivity: true })),
    play: async ({ canvasElement }) => {
        await expect(await within(canvasElement).findByText(/no net flows to draw/i)).toBeVisible()
    },
}

export const Failed: Story = {
    beforeEach: ({ msw }) => msw.use(fail('get', '/reports/money-flow')),
    play: async ({ canvasElement }) => {
        await expect(await within(canvasElement).findByText(/money flow/i)).toBeVisible()
    },
}

export const Loading: Story = { beforeEach: ({ msw }) => msw.use(hang('get', '/reports/money-flow')) }
