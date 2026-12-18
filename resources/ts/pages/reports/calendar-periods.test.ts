import { describe, expect, it } from 'vitest'
import { calendarSelection } from './calendar-periods'
import { DEFAULT_FILTERS } from './types'

const months = ['2025-07', '2025-02', '2025-01', '2014-12']

describe('calendarSelection', () => {
    it.each([
        ['month', ['2025-07', '2025-02', '2025-01', '2014-12']],
        ['quarter', ['2025-Q3', '2025-Q1', '2014-Q4']],
        ['year', ['2025', '2014']],
    ] as const)('offers only occupied %s periods, newest first', (periodType, options) => {
        const filters = { ...DEFAULT_FILTERS, periodType }
        expect(calendarSelection(filters, months)?.options).toEqual(options)
    })

    it('keeps a valid selection and otherwise falls back to the newest period', () => {
        const filters = { ...DEFAULT_FILTERS, periodType: 'quarter' as const, selectedQuarter: '2025-Q1' }
        expect(calendarSelection(filters, months)).toMatchObject({ field: 'selectedQuarter', value: '2025-Q1' })
        expect(calendarSelection({ ...filters, selectedQuarter: '2025-Q2' }, months)?.value).toBe('2025-Q3')
    })

    it('has no selection in an empty space and leaves non-calendar periods alone', () => {
        expect(calendarSelection({ ...DEFAULT_FILTERS, periodType: 'month' }, [])).toMatchObject({
            options: [],
            value: '',
        })
        expect(calendarSelection({ ...DEFAULT_FILTERS, periodType: 'custom' }, months)).toBeUndefined()
    })
})
