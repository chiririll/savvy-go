/** Account types an envelope may take from (`ledger` envelope rules). Credit, debt and space accounts are refused. */
export const ENVELOPE_SOURCE_TYPES = ['bank', 'cash', 'crypto'] as const
export type EnvelopeSourceType = (typeof ENVELOPE_SOURCE_TYPES)[number]

export interface EnvelopeTake {
    accountId: number
    /** Major units of the target's currency. */
    amount: number
}

/** An exact amount in one currency and what the accounts cover of it today. */
export interface EnvelopeTarget {
    currencyId: number
    amount: number
    filled: number
    complete: boolean
    takes: EnvelopeTake[]
}

export interface EnvelopeSource {
    accountId: number
    cap: number | null
}

export interface Envelope {
    id: number
    name: string
    /** Priority: lower fills first. */
    sortOrder: number
    closed: boolean
    closedAt: string | null
    complete: boolean
    targets: EnvelopeTarget[]
    /** In the order they are tried. */
    sources: EnvelopeSource[]
}

/** A source account with its balance split between the envelopes. */
export interface EnvelopeAccount {
    id: number
    name: string
    currencyId: number
    isActive: boolean
    balance: number
    assigned: number
    unassigned: number
}

export interface EnvelopeList {
    envelopes: Envelope[]
    accounts: EnvelopeAccount[]
}
