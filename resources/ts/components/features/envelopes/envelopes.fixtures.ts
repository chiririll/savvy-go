import { currencies } from '@/test/fixtures'
import type { Envelope, EnvelopeAccount, EnvelopeList, EnvelopeTarget } from '@/types'

export const [usd, eur, jpy] = currencies

export const target = (currencyId: number, amount: number, takes: [number, number][]): EnvelopeTarget => {
    const filled = takes.reduce((sum, [, value]) => sum + value, 0)
    return { currencyId, amount, filled, complete: filled >= amount, takes: takes.map(([accountId, value]) => ({ accountId, amount: value })) }
}
export const envelope = (id: number, name: string, targets: EnvelopeTarget[], closed = false): Envelope => ({
    id, name, sortOrder: id, closed, closedAt: closed ? '2026-11-01' : null,
    complete: !closed && targets.every((item) => item.complete), targets, sources: [],
})
const account = (id: number, name: string, currencyId: number, balance: number, unassigned: number, isActive = true): EnvelopeAccount => ({
    id, name, currencyId, isActive, balance, assigned: balance - unassigned, unassigned,
})

// Card 1 000, Savings 2 400 and Revolut 600 EUR; Cash 60 000 JPY. Laptop is short: Revolut gives it at most 200.
export const list: EnvelopeList = {
    envelopes: [
        envelope(1, 'Rent buffer', [target(eur.id, 600, [[10, 600]])]),
        envelope(2, 'Emergency fund', [target(eur.id, 1500, [[11, 1500]])]),
        envelope(3, 'Vacation', [target(eur.id, 1000, [[11, 900], [10, 100]]), target(jpy.id, 40000, [[13, 40000]])]),
        envelope(4, 'Laptop', [target(eur.id, 1400, [[10, 300], [12, 200]])]),
        envelope(5, 'Gifts', [target(eur.id, 300, [[12, 300]])]),
        envelope(6, 'Winter tires', [target(usd.id, 500, [])], true),
    ],
    accounts: [
        account(10, 'Card', eur.id, 1000, 0),
        account(11, 'Savings', eur.id, 2400, 0),
        account(12, 'Revolut', eur.id, 600, 100),
        account(13, 'Cash', jpy.id, 60000, 20000),
    ],
}

