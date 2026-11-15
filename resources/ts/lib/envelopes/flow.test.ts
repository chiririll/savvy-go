import { describe, expect, it } from 'vitest'
import type { Envelope, EnvelopeAccount, EnvelopeList, EnvelopeTarget } from '@/types'
import { ENVELOPE_COLORS, envelopeColor, envelopeFlow, flowCurrencies, focusEnvelope } from './flow'

const EUR = 1
const RSD = 2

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

// The example of docs/envelopes.md: Card 1 000 EUR, Savings 800 EUR, Cash 60 000 RSD.
const card = account(10, { name: 'Card', balance: 1000, assigned: 1000 })
const savings = account(11, { name: 'Savings', balance: 800, assigned: 800 })
const cash = account(12, { name: 'Cash', currencyId: RSD, balance: 60000, assigned: 40000, unassigned: 20000 })
const rent = envelope(1, {
    name: 'Rent buffer', complete: true,
    targets: [target({ amount: 600, filled: 600, complete: true, takes: [{ accountId: 10, amount: 600 }] })],
})
const vacation = envelope(2, {
    name: 'Vacation', complete: true,
    targets: [
        target({ amount: 1000, filled: 1000, complete: true, takes: [{ accountId: 11, amount: 800 }, { accountId: 10, amount: 200 }] }),
        target({ currencyId: RSD, amount: 40000, filled: 40000, complete: true, takes: [{ accountId: 12, amount: 40000 }] }),
    ],
})
const laptop = envelope(3, {
    name: 'Laptop',
    targets: [target({ amount: 900, filled: 200, takes: [{ accountId: 10, amount: 200 }, { accountId: 11, amount: 0 }] })],
})
const tires = envelope(4, { name: 'Winter tires', closed: true, targets: [target({ amount: 300 })] })
const list: EnvelopeList = { envelopes: [rent, vacation, laptop, tires], accounts: [card, savings, cash] }

describe('flowCurrencies', () => {
    it('lists the currencies of open targets in the order they first appear', () => {
        expect(flowCurrencies(list)).toEqual([EUR, RSD])
    })
    it('skips a currency only a closed envelope has', () => {
        const onlyClosed = { envelopes: [tires, envelope(5, { closed: true, targets: [target({ currencyId: 9 })] })], accounts: [] }
        expect(flowCurrencies(onlyClosed)).toEqual([])
    })
})

describe('envelopeFlow', () => {
    it('links each account to the envelopes that took from it, in priority order', () => {
        const flow = envelopeFlow(list, EUR, 2)
        expect(flow.links).toEqual([
            { source: 'account:10', target: 'envelope:1', amount: 600 },
            { source: 'account:11', target: 'envelope:2', amount: 800 },
            { source: 'account:10', target: 'envelope:2', amount: 200 },
            { source: 'account:10', target: 'envelope:3', amount: 200 },
        ])
    })

    it('has the accounts on one side and the open envelopes on the other', () => {
        const flow = envelopeFlow(list, EUR, 2)
        expect(flow.accounts.map((node) => node.name)).toEqual(['Card', 'Savings'])
        expect(flow.envelopes.map((node) => [node.name, node.filled, node.amount, node.shortfall])).toEqual([
            ['Rent buffer', 600, 600, 0],
            ['Vacation', 1000, 1000, 0],
            ['Laptop', 200, 900, 700],
        ])
    })

    it('gives every envelope the color of its place in the whole list', () => {
        const flow = envelopeFlow(list, EUR, 2)
        expect(flow.envelopes.map((node) => node.color)).toEqual([envelopeColor(0), envelopeColor(1), envelopeColor(2)])
    })

    it('draws no band for free or missing money, and counts the totals', () => {
        const flow = envelopeFlow(list, RSD, 2)
        expect(flow.links).toEqual([{ source: 'account:12', target: 'envelope:2', amount: 40000 }])
        expect(flow.totals).toEqual({ assigned: 40000, missing: 0 })
        expect(envelopeFlow(list, EUR, 2).totals).toEqual({ assigned: 1800, missing: 700 })
    })

    it('adds amounts exactly, not as floats', () => {
        const a = account(20)
        const b = account(21)
        const takes = [{ accountId: 20, amount: 0.1 }, { accountId: 21, amount: 0.2 }]
        const flow = envelopeFlow({ envelopes: [envelope(1, { targets: [target({ amount: 0.5, filled: 0.3, takes })] })], accounts: [a, b] }, EUR, 2)
        expect(0.1 + 0.2).not.toBe(0.3)
        expect(flow.totals.assigned).toBe(0.3)
        expect(flow.totals.missing).toBe(0.2)
    })

    it('leaves out accounts that give nothing and marks inactive ones', () => {
        const idle = account(30, { name: 'Idle' })
        const off = account(31, { name: 'Off', isActive: false, assigned: 5, balance: 5 })
        const spare = account(32, { name: 'Spare', unassigned: 5, balance: 5 })
        const withOff = envelope(3, { targets: [target({ amount: 900, filled: 205, takes: [{ accountId: 10, amount: 200 }, { accountId: 31, amount: 5 }] })] })
        const flow = envelopeFlow({ envelopes: [withOff], accounts: [card, idle, off, spare] }, EUR, 2)
        expect(flow.accounts.map((node) => [node.name, node.inactive])).toEqual([['Card', false], ['Off', true]])
    })

    it('keeps a target nothing covers, empty', () => {
        const empty = envelope(7, { targets: [target({ amount: 50 })] })
        const flow = envelopeFlow({ envelopes: [empty], accounts: [] }, EUR, 2)
        expect(flow.links).toEqual([])
        expect(flow.accounts).toEqual([])
        expect(flow.envelopes).toMatchObject([{ amount: 50, filled: 0, shortfall: 50 }])
    })
})

describe('focusEnvelope', () => {
    const flow = envelopeFlow(list, EUR, 2)

    it('keeps one envelope, its bands and the accounts that gave to it', () => {
        const focused = focusEnvelope(flow, 'envelope:2')
        expect(focused?.envelopes.map((node) => node.name)).toEqual(['Vacation'])
        expect(focused?.links).toEqual([
            { source: 'account:11', target: 'envelope:2', amount: 800 },
            { source: 'account:10', target: 'envelope:2', amount: 200 },
        ])
        expect(focused?.accounts.map((node) => node.name)).toEqual(['Card', 'Savings'])
    })

    it('sizes an account by what it gave to this envelope, and totals by the envelope', () => {
        const focused = focusEnvelope(flow, 'envelope:3')
        expect(focused?.accounts.map((node) => [node.name, node.assigned])).toEqual([['Card', 200]])
        expect(focused?.totals).toEqual({ assigned: 200, missing: 700 })
    })

    it('is null for an envelope not in the flow', () => {
        expect(focusEnvelope(flow, 'envelope:99')).toBeNull()
    })
})

describe('envelopeColor', () => {
    it('cycles through the palette', () => {
        expect(envelopeColor(ENVELOPE_COLORS.length)).toBe(envelopeColor(0))
        expect(envelopeColor(1)).not.toBe(envelopeColor(0))
    })
})
