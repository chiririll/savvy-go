import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'
import { http, HttpResponse } from 'msw'

import type { ActivityHeatmapData } from '@/api/reports'
import { fail, hang, reply } from '@/test/api-mocks'
import { currencies } from '@/test/fixtures'
import { useCurrenciesStore } from '@/stores/currencies'

import { DEFAULT_FILTERS } from '../../types'
import { ActivityHeatmap } from './ActivityHeatmap'

const days = (currency: string | null, values: number[], startDay = 1): ActivityHeatmapData => ({
    items: values.map((value, i) => ({
        date: new Date(Date.UTC(2030, 0, startDay + i)).toISOString().slice(0, 10),
        value,
        count: value > 0 ? 2 : 0,
    })),
    max: Math.max(0, ...values),
    currency,
})

const meta = {
    title: 'pages/reports/ActivityHeatmap',
    component: ActivityHeatmap,
    parameters: { layout: 'padded' },
    args: { filters: DEFAULT_FILTERS },
    beforeEach: ({ msw }) => {
        useCurrenciesStore.getState().setAll(currencies)
        msw.use(reply('get', '/reports/activity-heatmap', days('USD', [0, 12.5, 40.25, 0, 99.99, 5, 70])))
    },
} satisfies Meta<typeof ActivityHeatmap>

export default meta
type Story = StoryObj<typeof meta>

const cells = (root: HTMLElement) => root.querySelectorAll('[data-date]')

const hoverDay = async (canvasElement: HTMLElement, index: number) => {
    await within(canvasElement).findByText('Less')
    await userEvent.hover(cells(canvasElement)[index])
}

const tooltip = async (text: string | RegExp) => (await within(document.body).findAllByText(text))[0]

export const Default: Story = {
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement)
        await expect(await canvas.findByText('Less')).toBeVisible()
        await expect(canvas.getByText('More')).toBeVisible()
        await expect(cells(canvasElement)).toHaveLength(7)
    },
}

export const CalendarLayout: Story = {
    beforeEach: ({ msw }) => msw.use(reply('get', '/reports/activity-heatmap', {
        ...days('USD', Array(27).fill(0), 8),
        window: { start: '2030-01-08', end: '2030-02-03', selectedStart: '2030-01-10', selectedEnd: '2030-01-16' },
    })),
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement)
        const january = await canvas.findByText('Jan', { exact: true })
        const february = canvas.getByText('Feb', { exact: true })
        const wednesday = canvas.getByText('Wed', { exact: true })
        const friday = canvas.getByText('Fri', { exact: true })
        const [firstWednesday, nextWednesday, firstOfFebruary] = [1, 8, 24].map((i) =>
            cells(canvasElement)[i].getBoundingClientRect(),
        )

        await expect(january.getBoundingClientRect().left).toBeCloseTo(firstWednesday.left)
        await expect(february.getBoundingClientRect().left).toBeCloseTo(firstOfFebruary.left)
        await expect(february.getBoundingClientRect().bottom).toBeLessThan(firstOfFebruary.top)
        await expect(wednesday.getBoundingClientRect().right).toBeLessThan(firstWednesday.left)
        await expect(wednesday.getBoundingClientRect().top).toBeCloseTo(firstWednesday.top)
        await expect(canvas.getByText('Mon', { exact: true })).toBeVisible()
        await expect(canvas.queryByText('Tue', { exact: true })).not.toBeInTheDocument()
        await expect(friday.getBoundingClientRect().top).toBeCloseTo(firstOfFebruary.top)
        await expect(nextWednesday.top).toBeCloseTo(firstWednesday.top)
        await expect(nextWednesday.left).toBeGreaterThan(firstWednesday.left)
        await expect(cells(canvasElement)).toHaveLength(27)

    },
}

export const LongRange: Story = {
    decorators: [(Story) => <div className="max-w-xs"><Story /></div>],
    beforeEach: ({ msw }) => msw.use(http.get(/\/reports\/activity-heatmap$/, ({ request }) => {
        const params = new URL(request.url).searchParams
        if (params.get('year_context') !== 'true' || params.get('period_type') !== 'last_30_days') {
            return HttpResponse.json({ message: 'Expected year context for the selected period' }, { status: 400 })
        }
        return HttpResponse.json({ data: {
            ...days('USD', Array(361).fill(0), 6),
            window: { start: '2030-01-06', end: '2031-01-01', selectedStart: '2030-12-03', selectedEnd: '2031-01-01' },
        } })
    })),
    play: async ({ canvasElement }) => {
        const chart = await within(canvasElement).findByRole('region', { name: 'Spending activity' })
        const days = cells(chart)
        await expect(days).toHaveLength(361)
        await expect(chart.querySelectorAll('[data-future-date]')).toHaveLength(0)
        await expect(days[0]).toHaveStyle({ gridRow: '2', gridColumn: '2' })
        await expect(chart.scrollWidth).toBeGreaterThan(chart.clientWidth)
        await expect(chart.scrollLeft).toBeCloseTo(chart.scrollWidth - chart.clientWidth, 0)
        const lastCell = days[days.length - 1]
        const lastMonth = within(chart).getAllByText('Jan', { exact: true }).at(-1)!
        await expect(lastCell.getBoundingClientRect().right).toBeCloseTo(chart.getBoundingClientRect().right, 0)
        await expect(lastMonth.getBoundingClientRect().right).toBeCloseTo(chart.getBoundingClientRect().right, 0)
        await expect(within(chart).getByText('Mon', { exact: true }).getBoundingClientRect().left)
            .toBeCloseTo(chart.getBoundingClientRect().left)
    },
}

export const CurrentYear: Story = {
    args: { filters: { ...DEFAULT_FILTERS, periodType: 'year', selectedYear: '2030' } },
    beforeEach: ({ msw }) => msw.use(reply('get', '/reports/activity-heatmap', {
        ...days('USD', Array(27).fill(0)),
        window: { start: '2030-01-01', end: '2030-12-31', selectedStart: '2030-01-01', selectedEnd: '2030-12-31' },
    })),
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement)
        await expect(await canvas.findByText('Dec', { exact: true })).toBeInTheDocument()
        await expect(cells(canvasElement)).toHaveLength(27)
        const chart = canvas.getByRole('region', { name: 'Spending activity' })
        await expect(chart.scrollLeft).toBe(0)
        await expect(chart.querySelectorAll('[data-future-date]')).toHaveLength(365 - 27)
        await expect(chart.querySelector('[data-future-date="2030-12-31"]')).toHaveClass('bg-muted')

        await expect(canvas.queryByText('Selected period', { exact: true })).not.toBeInTheDocument()
    },
}

export const CurrentMonth: Story = {
    args: { filters: { ...DEFAULT_FILTERS, periodType: 'month', selectedMonth: '2030-01' } },
    beforeEach: ({ msw }) => msw.use(reply('get', '/reports/activity-heatmap', {
        ...days('USD', Array(29).fill(0), -1),
        window: { start: '2029-12-30', end: '2030-01-31', selectedStart: '2030-01-01', selectedEnd: '2030-01-31' },
    })),
    play: async ({ canvasElement }) => {
        const chart = await within(canvasElement).findByRole('region', { name: 'Spending activity' })
        await expect(cells(chart)).toHaveLength(29)
        const futureDays = Array.from(chart.querySelectorAll('[data-future-date]'))
        await expect(futureDays.map((day) => day.getAttribute('data-future-date')))
            .toEqual(['2030-01-28', '2030-01-29', '2030-01-30', '2030-01-31'])
        const noExpenses = getComputedStyle(cells(chart)[0]).backgroundColor
        for (const day of futureDays) {
            await expect(getComputedStyle(day).backgroundColor).toBe(noExpenses)
        }
    },
}


export const MedianColor: Story = {
    beforeEach: ({ msw }) => msw.use(reply('get', '/reports/activity-heatmap', days('USD', [0, 0, 1, 10, 10_000]))),
    play: async ({ canvasElement }) => {
        await within(canvasElement).findByText('Less')
        const [, , small, median, large] = cells(canvasElement)
        await expect(median).toHaveStyle({ backgroundColor: 'rgb(251, 170, 47)' })
        await expect(small).not.toHaveStyle({ backgroundColor: 'rgb(251, 170, 47)' })
        await expect(large).toHaveStyle({ backgroundColor: 'rgb(239, 68, 68)' })
    },
}

export const TooltipShowsTheAmount: Story = {
    play: async ({ canvasElement }) => {
        await hoverDay(canvasElement, 4)
        await expect(await tooltip('99.99 $')).toBeVisible()
    },
}

export const TooltipOfAQuietDay: Story = {
    play: async ({ canvasElement }) => {
        await hoverDay(canvasElement, 0)
        await expect(await tooltip(/no expenses/i)).toBeVisible()
    },
}

export const InYen: Story = {
    beforeEach: ({ msw }) => msw.use(reply('get', '/reports/activity-heatmap', days('JPY', [0, 1200, 56_000]))),
    play: async ({ canvasElement }) => {
        await hoverDay(canvasElement, 2)
        await expect(await tooltip('56,000 ¥')).toBeVisible()
    },
}

export const InDinar: Story = {
    beforeEach: ({ msw }) => msw.use(reply('get', '/reports/activity-heatmap', days('KWD', [0, 1.5, 12.345]))),
    play: async ({ canvasElement }) => {
        await hoverDay(canvasElement, 2)
        await expect(await tooltip(/12\.345/)).toBeVisible()
    },
}

// A month of nothing still draws its days, all of them grey.
export const NothingSpent: Story = {
    beforeEach: ({ msw }) => msw.use(reply('get', '/reports/activity-heatmap', days('USD', [0, 0, 0, 0]))),
    play: async ({ canvasElement }) => {
        await within(canvasElement).findByText('Less')
        await expect(canvasElement.querySelectorAll('[data-date].bg-muted')).toHaveLength(4)
    },
}

export const Empty: Story = {
    beforeEach: ({ msw }) => msw.use(reply('get', '/reports/activity-heatmap', days('USD', []))),
    play: async ({ canvasElement }) => {
        await expect(await within(canvasElement).findByText(/no data/i)).toBeVisible()
    },
}

export const Failed: Story = {
    beforeEach: ({ msw }) => msw.use(fail('get', '/reports/activity-heatmap')),
    play: async ({ canvasElement }) => {
        await expect(await within(canvasElement).findByText(/heatmap/i)).toBeVisible()
    },
}

export const Loading: Story = { beforeEach: ({ msw }) => msw.use(hang('get', '/reports/activity-heatmap')) }
