import { fromUnits, numberToAmount, toUnits } from '@/lib/format/decimal-amount'
import type { EnvelopeList } from '@/types'
import { targetShortfall } from './envelopes'

/** One color per envelope, by its place in the list; readable on light and dark. Kept away from green and red, which mean complete and error. */
export const ENVELOPE_COLORS = [
    '#60a5fa', // blue-400
    '#2dd4bf', // teal-400
    '#fb923c', // orange-400
    '#a78bfa', // violet-400
    '#facc15', // yellow-400
    '#f472b6', // pink-400
    '#22d3ee', // cyan-400
    '#818cf8', // indigo-400
    '#a3e635', // lime-400
    '#e879f9', // fuchsia-400
] as const

export function envelopeColor(index: number): string {
    return ENVELOPE_COLORS[index % ENVELOPE_COLORS.length]
}

export const accountNode = (id: number) => `account:${id}`
export const envelopeNode = (id: number) => `envelope:${id}`

export interface FlowAccount {
    key: string
    id: number
    name: string
    balance: number
    /** What the open envelopes took from it, exact. */
    assigned: number
    inactive: boolean
}

export interface FlowEnvelope {
    key: string
    id: number
    /** The envelope's place in the whole list, closed ones included, from 1. */
    priority: number
    name: string
    color: string
    /** The target in this currency, what the accounts cover of it and what is still missing. Major units. */
    amount: number
    filled: number
    shortfall: number
    complete: boolean
}

export interface FlowLink {
    source: string
    target: string
    /** Major units of the flow's currency. */
    amount: number
}

export interface EnvelopeFlow {
    accounts: FlowAccount[]
    envelopes: FlowEnvelope[]
    links: FlowLink[]
    /** Exact sums, major units: taken by envelopes, and not covered by any account. */
    totals: { assigned: number; missing: number }
}

/** The currencies an open envelope has a target in, in the order they first appear. */
export function flowCurrencies(list: EnvelopeList): number[] {
    const out: number[] = []
    for (const envelope of list.envelopes) {
        if (envelope.closed) continue
        for (const target of envelope.targets) {
            if (!out.includes(target.currencyId)) out.push(target.currencyId)
        }
    }
    return out
}

/**
 * The money of one currency as a flow: from the source accounts to the open envelopes, in priority order.
 * Only money an envelope took is a link. What a target still needs is its `shortfall`, drawn as the empty part of
 * the envelope; free money is not drawn. Nothing is converted: every amount here is in `currencyId`.
 */
export function envelopeFlow(list: EnvelopeList, currencyId: number, decimals: number): EnvelopeFlow {
    const units = (value: number) => toUnits(numberToAmount(value, decimals), decimals) ?? 0n
    const major = (value: bigint) => Number(fromUnits(value, decimals))

    const links: FlowLink[] = []
    const envelopes: FlowEnvelope[] = []
    let assigned = 0n
    let missing = 0n

    list.envelopes.forEach((envelope, index) => {
        if (envelope.closed) return
        const target = envelope.targets.find((candidate) => candidate.currencyId === currencyId)
        if (!target) return
        const key = envelopeNode(envelope.id)
        for (const take of target.takes) {
            if (take.amount <= 0) continue
            links.push({ source: accountNode(take.accountId), target: key, amount: take.amount })
            assigned += units(take.amount)
        }
        const shortfall = target.complete ? 0 : targetShortfall(target, decimals)
        missing += units(shortfall)
        envelopes.push({
            key,
            id: envelope.id,
            priority: index + 1,
            name: envelope.name,
            color: envelopeColor(index),
            amount: target.amount,
            filled: target.filled,
            shortfall,
            complete: target.complete,
        })
    })

    const linked = new Set(links.map((link) => link.source))
    const accounts = list.accounts
        .filter((account) => account.currencyId === currencyId && linked.has(accountNode(account.id)))
        .map((account) => ({
            key: accountNode(account.id),
            id: account.id,
            name: account.name,
            balance: account.balance,
            assigned: account.assigned,
            inactive: !account.isActive,
        }))

    return { accounts, envelopes, links, totals: { assigned: major(assigned), missing: major(missing) } }
}

/**
 * One envelope of a flow and the accounts that gave to it. An account is sized by what it gave to this envelope
 * (a target takes from an account once, so that is one link, exact); the totals are the envelope's own.
 */
export function focusEnvelope(flow: EnvelopeFlow, key: string): EnvelopeFlow | null {
    const envelope = flow.envelopes.find((candidate) => candidate.key === key)
    if (!envelope) return null
    const links = flow.links.filter((link) => link.target === key)
    const given = new Map(links.map((link) => [link.source, link.amount]))
    const accounts = flow.accounts
        .filter((account) => given.has(account.key))
        .map((account) => ({ ...account, assigned: given.get(account.key) ?? 0 }))
    return { accounts, envelopes: [envelope], links, totals: { assigned: envelope.filled, missing: envelope.shortfall } }
}
