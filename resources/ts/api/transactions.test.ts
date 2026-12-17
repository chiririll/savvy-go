import { expect, it, vi } from 'vitest'
import { apiClient } from './client'
import { transactionsApi } from './transactions'

it('sends the same money-flow filters to the transaction list and day totals', async () => {
    const get = vi.spyOn(apiClient, 'get').mockResolvedValue({ data: { data: [] } })
    try {
        const filters = {
            type: 'expense' as const,
            from_account_id: 3,
            to_account_id: 4,
            category_ids: [5],
            report_category_ids: [6],
            include_subcategories: true,
            include_transfer_fees: true,
        }
        await transactionsApi.getAll(filters)
        await transactionsApi.getDayTotals(filters, ['2026-01-01'])
        expect(get).toHaveBeenCalledTimes(2)
        for (const [url] of get.mock.calls) {
            const params = new URL(url, 'http://localhost').searchParams
            expect(Object.fromEntries(params)).toMatchObject({
                type: 'expense',
                from_account_id: '3',
                to_account_id: '4',
                'category_ids[]': '5',
                'report_category_ids[]': '6',
                include_subcategories: 'true',
                include_transfer_fees: 'true',
            })
        }
    } finally {
        get.mockRestore()
    }
})
