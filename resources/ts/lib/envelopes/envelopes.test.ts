import { describe, expect, it } from 'vitest'
import type { Envelope, EnvelopeList, EnvelopeTarget } from '@/types'
import { freeByCurrency, progressSegments, takenByHigher, targetHasSource, targetPercent, targetShortfall, unassignedByAccount } from './envelopes'

const target = (over: Partial<EnvelopeTarget> = {}): EnvelopeTarget => ({
    currencyId: 1, amount: 100, filled: 0, complete: false, takes: [], ...over,
})
const envelope = (id: number, over: Partial<Envelope> = {}): Envelope => ({
    id, name: `E${id}`, sortOrder: id, closed: false, closedAt: null, complete: false,
    targets: [target()], sources: [{ accountId: 10, cap: null }], ...over,
})
const account = (id: number, currencyId = 1) => ({
    id, name: `A${id}`, currencyId, isActive: true, balance: 0, assigned: 0, unassigned: id,
})

describe('targetPercent', () => {
    it('is the filled share', () => expect(targetPercent({ amount: 200, filled: 50 })).toBe(25))
    it('stops at 100', () => expect(targetPercent({ amount: 100, filled: 120 })).toBe(100))
    it('is 0 without an amount', () => expect(targetPercent({ amount: 0, filled: 0 })).toBe(0))
})

describe('targetShortfall', () => {
    it('is exact where floats are not', () => {
        expect(0.3 - 0.1).not.toBe(0.2)
        expect(targetShortfall({ amount: 0.3, filled: 0.1 }, 2)).toBe(0.2)
    })
    it('respects the decimals of the currency', () => expect(targetShortfall({ amount: 40000, filled: 100 }, 0)).toBe(39900))
})

describe('takenByHigher', () => {
    const higher = envelope(1, { targets: [target({ takes: [{ accountId: 10, amount: 200 }, { accountId: 11, amount: 5 }] })] })
    const mine = envelope(2, { targets: [target({ amount: 900, filled: 700 })] })
    const list: EnvelopeList = { envelopes: [higher, mine], accounts: [account(10), account(11)] }

    it('names what higher envelopes took from this one’s sources', () => {
        expect(takenByHigher(list, mine, mine.targets[0])).toEqual([
            { envelopeId: 1, envelopeName: 'E1', accountId: 10, amount: 200 },
        ])
    })
    it('ignores lower envelopes', () => {
        expect(takenByHigher(list, higher, higher.targets[0])).toEqual([])
    })
    it('ignores closed envelopes and other currencies', () => {
        const closed = { ...list, envelopes: [{ ...higher, closed: true }, mine] }
        expect(takenByHigher(closed, mine, mine.targets[0])).toEqual([])
        expect(takenByHigher(list, mine, target({ currencyId: 2 }))).toEqual([])
    })
})

describe('account helpers', () => {
    const list: EnvelopeList = { envelopes: [envelope(1)], accounts: [account(10), account(11, 2)] }
    it('maps unassigned by account', () => {
        expect(unassignedByAccount(list).get(11)).toBe(11)
        expect(unassignedByAccount(undefined).size).toBe(0)
    })
    it('finds a target without a source', () => {
        expect(targetHasSource(list, list.envelopes[0], target())).toBe(true)
        expect(targetHasSource(list, list.envelopes[0], target({ currencyId: 2 }))).toBe(false)
    })
})

describe('freeByCurrency', () => {
    const decimals = (id: number) => (id === 2 ? 0 : 2)
    const free = (id: number, currencyId: number, unassigned: number) => ({ ...account(id, currencyId), unassigned })

    it('adds up the unassigned money per currency, exactly, in the order the currencies appear', () => {
        const list: EnvelopeList = { envelopes: [], accounts: [free(1, 1, 0.1), free(2, 2, 20000), free(3, 1, 0.2)] }
        expect(freeByCurrency(list, decimals)).toEqual([{ currencyId: 1, amount: 0.3 }, { currencyId: 2, amount: 20000 }])
    })

    it('leaves out currencies with nothing free', () => {
        const list: EnvelopeList = { envelopes: [], accounts: [free(1, 1, 0), free(2, 2, -5)] }
        expect(freeByCurrency(list, decimals)).toEqual([])
    })
})

describe('progressSegments', () => {
    it('puts every filled part first, then every part still left, in the order of the targets', () => {
        const targets = [
            target({ currencyId: 1, amount: 200, filled: 50 }),
            target({ currencyId: 2, amount: 100, filled: 100 }),
            target({ currencyId: 3, amount: 10, filled: 5 }),
        ]
        expect(progressSegments(targets).map((segment) => [segment.kind, segment.currencyId])).toEqual([
            ['filled', 1], ['filled', 2], ['filled', 3], ['left', 1], ['left', 3],
        ])
    })

    it('gives every currency an equal share of the bar, split by how full it is', () => {
        const targets = [target({ currencyId: 1, amount: 200, filled: 50 }), target({ currencyId: 2, amount: 100, filled: 0 })]
        expect(progressSegments(targets).map((segment) => segment.share)).toEqual([12.5, 37.5, 50])
        const total = progressSegments(targets).reduce((sum, segment) => sum + segment.share, 0)
        expect(total).toBe(100)
    })

    it('is empty without targets', () => {
        expect(progressSegments([])).toEqual([])
    })
})
