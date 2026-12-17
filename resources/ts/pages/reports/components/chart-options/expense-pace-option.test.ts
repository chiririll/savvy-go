// @vitest-environment node

import { init, type EChartsOption } from 'echarts'
import { expect, it } from 'vitest'

import type { ChartTheme } from '@/lib/ui/chart-theme'

import { processMonthData } from './expense-pace'
import { buildChartOption } from './expense-pace-option'

const theme: ChartTheme = {
    isDark: false,
    text: '#000',
    textStrong: '#000',
    axisLine: '#ccc',
    splitLine: '#ccc',
    surface: '#fff',
    tooltip: { backgroundColor: '#fff', borderColor: '#ccc', textStyle: { color: '#000' } },
}

function optionsForPreviousMonth(previousMonthDailyExpenses: number[] | null, daysInMonth = 31) {
    const data = processMonthData({
        budget: null,
        dailyExpenses: Array(daysInMonth).fill(50),
        previousMonthDailyExpenses,
        currentDay: 17,
        daysInMonth,
        totalSpent: 50,
        monthStart: daysInMonth === 28 ? '2026-02-01' : '2026-03-01',
        monthEnd: daysInMonth === 28 ? '2026-02-28' : '2026-03-31',
    })
    return buildChartOption(data, null, theme, false)
}

it('shows a shorter previous month as a dotted line without padding and fits it on the axis', () => {
    const previousMonth = Array.from({ length: 28 }, (_, i) => (i + 1) * 25)
    const option = optionsForPreviousMonth(previousMonth)
    const comparison = option.series.find((series) => series.lineStyle?.type === 'dotted')
    expect(comparison?.data).toEqual(previousMonth)
    expect(option).not.toHaveProperty('legend')
    expect(option.yAxis).toHaveProperty('max', expect.closeTo(770))
    expect(option.tooltip.formatter([{ seriesName: comparison.name, axisValue: 28, value: 700 }])).toContain(comparison.name)
})

it('does not extend the chart past the displayed month if the comparison month is longer', () => {
    const previousMonth = [...Array(28).fill(50), 200, 400, 800]
    const option = optionsForPreviousMonth(previousMonth, 28)
    const comparison = option.series.find((series) => series.lineStyle?.type === 'dotted')
    expect(comparison?.data).toEqual(previousMonth.slice(0, 28))
    expect(option.yAxis).toHaveProperty('max', 100)
})

it('omits the comparison without previous-month data', () => {
    const option = optionsForPreviousMonth(null)
    expect(option.series).toHaveLength(2)
})

it.each([1, 17, 31])('draws the Today marker on the spending line on day %i', (currentDay) => {
    const data = processMonthData({
        budget: null,
        dailyExpenses: Array.from({ length: 31 }, (_, i) => 10 * Math.min(i + 1, currentDay)),
        previousMonthDailyExpenses: null,
        currentDay,
        daysInMonth: 31,
        totalSpent: 10 * currentDay,
        monthStart: '2026-12-01',
        monthEnd: '2026-12-31',
    })
    const option = buildChartOption(data, null, theme, false) as unknown as EChartsOption
    const chart = init(null, undefined, { renderer: 'svg', ssr: true, width: 700, height: 300 })
    try {
        chart.setOption({ ...option, animation: false })
        const [spending, today] = chart['getModel']().getSeries()
        const points = spending.getData().getLayout('points')
        const [x, y] = today.getData().getItemLayout(0)
        const endpoint = (currentDay - 1) * 2
        expect(x).toBeCloseTo(points[endpoint], 3)
        expect(y).toBeCloseTo(points[endpoint + 1], 3)
    } finally {
        chart.dispose()
    }
})
