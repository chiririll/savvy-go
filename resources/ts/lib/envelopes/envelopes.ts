import { numberToAmount, subtractAmounts } from '@/lib/format/decimal-amount'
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
