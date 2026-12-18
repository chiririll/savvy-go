import type { PeriodType, ReportFilters } from './types'

export function isCalendarPeriod(period: PeriodType): period is 'month' | 'quarter' | 'year' {
    return period === 'month' || period === 'quarter' || period === 'year'
}

const calendarFields = { month: 'selectedMonth', quarter: 'selectedQuarter', year: 'selectedYear' } as const

export function calendarSelection(filters: ReportFilters, months: readonly string[] = []) {
    const period = filters.periodType
    if (!isCalendarPeriod(period)) return

    const field = calendarFields[period]
    const options = [...new Set(months.map((month) => {
        if (period === 'month') return month
        const [year, number] = month.split('-').map(Number)
        return period === 'year' ? String(year) : `${year}-Q${Math.ceil(number / 3)}`
    }))]
    const selected = filters[field]
    return { period, field, options, value: options.includes(selected) ? selected : options[0] ?? '' }
}

export type CalendarSelection = NonNullable<ReturnType<typeof calendarSelection>>
