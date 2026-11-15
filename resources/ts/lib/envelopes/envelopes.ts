import { fromUnits, numberToAmount, subtractAmounts, toUnits } from '@/lib/format/decimal-amount'
import type { Envelope, EnvelopeList, EnvelopeTarget } from '@/types'

/** How full a target is, 0 to 100. Only for a bar: amounts are never computed from it. */
export function targetPercent(target: Pick<EnvelopeTarget, 'amount' | 'filled'>): number {
    return target.amount > 0 ? Math.min(100, (target.filled / target.amount) * 100) : 0
}

/** What a target still needs, exact: both sides are scaled to the currency's smallest unit. */
export function targetShortfall(target: Pick<EnvelopeTarget, 'amount' | 'filled'>, decimals: number): number {
    const left = subtractAmounts(numberToAmount(target.amount, decimals), numberToAmount(target.filled, decimals), decimals)
    return left === null ? 0 : Number(left)
}

/** Money a higher envelope took from an account the short target could have used. */
export interface Taken {
    envelopeId: number
    envelopeName: string
    accountId: number
    /** Major units of the target's currency. */
    amount: number
}

/**
 * Why a target is short: the envelopes above this one that took from its sources in the target's currency.
 * Envelopes come in priority order, so those before it in the list are the higher ones.
 */
export function takenByHigher(list: EnvelopeList, envelope: Envelope, target: EnvelopeTarget): Taken[] {
    const accounts = new Map(list.accounts.map((account) => [account.id, account]))
    const mine = new Set(
        envelope.sources
            .filter((source) => accounts.get(source.accountId)?.currencyId === target.currencyId)
            .map((source) => source.accountId),
    )
    const out: Taken[] = []
    for (const other of list.envelopes) {
        if (other.id === envelope.id) break
        if (other.closed) continue
        const same = other.targets.find((t) => t.currencyId === target.currencyId)
        for (const take of same?.takes ?? []) {
            if (mine.has(take.accountId) && take.amount > 0) {
                out.push({ envelopeId: other.id, envelopeName: other.name, accountId: take.accountId, amount: take.amount })
            }
        }
    }
    return out
}

/** Unassigned money per source account, by account id. */
export function unassignedByAccount(list?: EnvelopeList): Map<number, number> {
    return new Map((list?.accounts ?? []).map((account) => [account.id, account.unassigned]))
}

/** Envelopes with a target in a currency that has no source (the account was deleted): nothing can fill them. */
export function targetHasSource(list: EnvelopeList, envelope: Envelope, target: EnvelopeTarget): boolean {
    const accounts = new Map(list.accounts.map((account) => [account.id, account]))
    return envelope.sources.some((source) => accounts.get(source.accountId)?.currencyId === target.currencyId)
}

/** Money no envelope took, summed per currency exactly, in the order the currencies first appear. */
export function freeByCurrency(list: EnvelopeList, decimalsOf: (currencyId: number) => number): { currencyId: number; amount: number }[] {
    const sums = new Map<number, bigint>()
    for (const account of list.accounts) {
        if (account.unassigned <= 0) continue
        const decimals = decimalsOf(account.currencyId)
        const units = toUnits(numberToAmount(account.unassigned, decimals), decimals) ?? 0n
        sums.set(account.currencyId, (sums.get(account.currencyId) ?? 0n) + units)
    }
    return [...sums].map(([currencyId, units]) => ({ currencyId, amount: Number(fromUnits(units, decimalsOf(currencyId))) }))
}

export interface ProgressSegment {
    currencyId: number
    kind: 'filled' | 'left'
    /** Percent of the whole bar. Only for drawing: amounts are never computed from it. */
    share: number
}

/**
 * The parts of an envelope's bar: what every target has, then what every target still lacks. Each currency gets
 * an equal share of the bar, since amounts in different currencies cannot be compared. Empty parts are left out.
 */
export function progressSegments(targets: Pick<EnvelopeTarget, 'currencyId' | 'amount' | 'filled'>[]): ProgressSegment[] {
    if (targets.length === 0) return []
    const each = 100 / targets.length
    const filled = targets.map((target) => ({ currencyId: target.currencyId, kind: 'filled' as const, share: (each * targetPercent(target)) / 100 }))
    const left = targets.map((target) => ({ currencyId: target.currencyId, kind: 'left' as const, share: each - (each * targetPercent(target)) / 100 }))
    return [...filled, ...left].filter((segment) => segment.share > 0)
}
