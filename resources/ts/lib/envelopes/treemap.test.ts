import { describe, expect, it } from 'vitest'
import type { Envelope, EnvelopeAccount, EnvelopeList, EnvelopeTarget } from '@/types'
import { envelopeFlow } from './flow'
import { accountColumns, stripTreemap, treemapTiles } from './treemap'

const EUR = 1

const target = (over: Partial<EnvelopeTarget> = {}): EnvelopeTarget => ({
    currencyId: EUR, amount: 100, filled: 0, complete: false, takes: [], ...over,
})
const envelope = (id: number, over: Partial<Envelope> = {}): Envelope => ({
    id, name: `E${id}`, sortOrder: id, closed: false, closedAt: null, complete: false,
    targets: [target()], sources: [], ...over,
})
const account = (id: number, over: Partial<EnvelopeAccount> = {}): EnvelopeAccount => ({
    id, name: `A${id}`, currencyId: EUR, isActive: true, balance: 0, assigned: 0, unassigned: 0, ...over,
})

describe('stripTreemap', () => {
    const items = [
        { key: 'a', weight: 600 },
        { key: 'b', weight: 1500 },
        { key: 'c', weight: 1000 },
        { key: 'd', weight: 1400 },
        { key: 'e', weight: 300 },
        { key: 'f', weight: 100 },
    ]
    const area = (rect: { w: number; h: number }) => rect.w * rect.h

    it('gives every item an area proportional to its weight', () => {
        const rects = stripTreemap(items, 800, 360)
        const total = items.reduce((sum, item) => sum + item.weight, 0)
        for (const rect of rects) {
            expect(area(rect) / (800 * 360)).toBeCloseTo(rect.weight / total, 6)
        }
    })

    it('fills the box exactly and stays inside it', () => {
        const rects = stripTreemap(items, 800, 360)
        expect(rects.reduce((sum, rect) => sum + area(rect), 0)).toBeCloseTo(800 * 360, 4)
        for (const rect of rects) {
            expect(rect.x).toBeGreaterThanOrEqual(-1e-9)
            expect(rect.y).toBeGreaterThanOrEqual(-1e-9)
            expect(rect.x + rect.w).toBeLessThanOrEqual(800 + 1e-9)
            expect(rect.y + rect.h).toBeLessThanOrEqual(360 + 1e-9)
        }
    })

    it('does not overlap tiles', () => {
        const rects = stripTreemap(items, 800, 360)
        for (const [i, a] of rects.entries()) {
            for (const b of rects.slice(i + 1)) {
                const overlapX = Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)
                const overlapY = Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y)
                expect(overlapX > 1e-6 && overlapY > 1e-6).toBe(false)
            }
        }
    })

    it('keeps the input order, reading left to right and top to bottom', () => {
        const rects = stripTreemap(items, 800, 360)
        expect(rects.map((rect) => rect.key)).toEqual(['a', 'b', 'c', 'd', 'e', 'f'])
        expect(rects[0]).toMatchObject({ x: 0, y: 0 })
        for (const [i, rect] of rects.slice(1).entries()) {
            const before = rects[i]
            const sameRow = Math.abs(rect.y - before.y) < 1e-6 && rect.x > before.x
            const nextRow = rect.y > before.y + 1e-6 && Math.abs(rect.x) < 1e-6
            expect(sameRow || nextRow).toBe(true)
        }
    })

    it('keeps tiles reasonably square', () => {
        for (const rect of stripTreemap(items, 800, 360)) {
            expect(Math.max(rect.w / rect.h, rect.h / rect.w)).toBeLessThan(6)
        }
    })

    it('gives one item the whole box', () => {
        expect(stripTreemap([{ key: 'a', weight: 5 }], 200, 100)).toEqual([{ key: 'a', weight: 5, x: 0, y: 0, w: 200, h: 100 }])
    })

    it('skips items without weight and returns nothing for an empty box', () => {
        expect(stripTreemap([{ key: 'a', weight: 0 }, { key: 'b', weight: -1 }], 100, 100)).toEqual([])
        expect(stripTreemap([{ key: 'a', weight: 1 }], 0, 100)).toEqual([])
        expect(stripTreemap([], 100, 100)).toEqual([])
    })
})

// Card 1 000 / Savings 2 400 / Revolut 600 EUR. Laptop is short: Revolut gives it at most 200. 100 stay free.
const card = account(10, { name: 'Card', balance: 1000, assigned: 1000 })
const savings = account(11, { name: 'Savings', balance: 2400, assigned: 2400 })
const revolut = account(12, { name: 'Revolut', balance: 600, assigned: 500, unassigned: 100 })
const rent = envelope(1, {
    name: 'Rent', complete: true,
    targets: [target({ amount: 600, filled: 600, complete: true, takes: [{ accountId: 10, amount: 600 }] })],
})
const emergency = envelope(2, {
    name: 'Emergency', complete: true,
    targets: [target({ amount: 1500, filled: 1500, complete: true, takes: [{ accountId: 11, amount: 1500 }] })],
})
const vacation = envelope(3, {
    name: 'Vacation', complete: true,
    targets: [target({ amount: 1000, filled: 1000, complete: true, takes: [{ accountId: 11, amount: 900 }, { accountId: 10, amount: 100 }] })],
})
const laptop = envelope(4, {
    name: 'Laptop',
    targets: [target({ amount: 1400, filled: 500, takes: [{ accountId: 10, amount: 300 }, { accountId: 12, amount: 200 }] })],
})
const gifts = envelope(5, {
    name: 'Gifts', complete: true,
    targets: [target({ amount: 300, filled: 300, complete: true, takes: [{ accountId: 12, amount: 300 }] })],
})
const closed = envelope(6, { name: 'Tires', closed: true, targets: [target({ amount: 400 })] })
const list: EnvelopeList = {
    envelopes: [rent, emergency, vacation, laptop, gifts, closed],
    accounts: [card, savings, revolut],
}

describe('treemapTiles', () => {
    const flow = envelopeFlow(list, EUR, 2)

    it('makes one tile per open envelope, sized by its target', () => {
        const tiles = treemapTiles(flow)
        expect(tiles.map((tile) => [tile.name, tile.weight])).toEqual([
            ['Rent', 600], ['Emergency', 1500], ['Vacation', 1000], ['Laptop', 1400], ['Gifts', 300],
        ])
    })

    it('has no tile for free money', () => {
        expect(treemapTiles(flow)).toHaveLength(5)
    })

    it('carries what is covered and what is missing, exactly', () => {
        const tile = treemapTiles(flow).find((candidate) => candidate.name === 'Laptop')
        expect(tile).toMatchObject({ amount: 1400, filled: 500, shortfall: 900, complete: false })
        expect(treemapTiles(flow).find((candidate) => candidate.name === 'Rent')).toMatchObject({ shortfall: 0, complete: true })
    })

    it('numbers the tiles by priority in the whole list', () => {
        expect(treemapTiles(flow).map((tile) => tile.priority)).toEqual([1, 2, 3, 4, 5])
        const later = envelopeFlow({ envelopes: [closed, gifts], accounts: [revolut] }, EUR, 2)
        expect(treemapTiles(later).map((tile) => tile.priority)).toEqual([2])
    })

    it('keeps the color of the envelope in the flow', () => {
        const tile = treemapTiles(flow).find((candidate) => candidate.name === 'Vacation')
        expect(tile?.color).toBe(flow.envelopes[2].color)
    })
})

describe('accountColumns', () => {
    const flow = envelopeFlow(list, EUR, 2)
    const { columns, max } = accountColumns(flow)

    it('has one column per source account, in list order', () => {
        expect(columns.map((column) => column.name)).toEqual(['Card', 'Savings', 'Revolut'])
    })

    it('splits an account between the envelopes that took from it, in priority order', () => {
        expect(columns[2].segments.map((segment) => [segment.name, segment.amount])).toEqual([['Laptop', 200], ['Gifts', 300]])
    })

    it('is as tall as what the envelopes took, not the balance', () => {
        expect(columns.map((column) => column.total)).toEqual([1000, 2400, 500])
        expect(columns[2].balance).toBe(600)
    })

    it('scales every column by the largest one', () => {
        expect(max).toBe(2400)
    })

    it('gives the segments the colors of the envelopes', () => {
        const segment = columns[1].segments.find((candidate) => candidate.name === 'Emergency')
        expect(segment?.color).toBe(flow.envelopes[1].color)
    })

    it('is empty when no account has money for an envelope', () => {
        const empty = accountColumns(envelopeFlow({ envelopes: [], accounts: [] }, EUR, 2))
        expect(empty).toEqual({ columns: [], max: 0 })
    })
})
