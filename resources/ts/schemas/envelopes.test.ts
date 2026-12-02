import { describe, expect, it } from 'vitest'
import { envelopeSchema } from './envelopes'

const valid = {
    name: 'Vacation',
    targets: [{ currency_id: 1, amount: 1000 }, { currency_id: 2, amount: 40000 }],
    sources: [{ account_id: 5, cap: null }, { account_id: 6, cap: 300 }],
}

describe('envelopeSchema', () => {
    it('accepts a target per currency with sources', () => {
        expect(envelopeSchema.safeParse(valid).success).toBe(true)
    })

    it('needs a target and a source', () => {
        expect(envelopeSchema.safeParse({ ...valid, targets: [] }).success).toBe(false)
        expect(envelopeSchema.safeParse({ ...valid, sources: [] }).success).toBe(false)
    })

    it('refuses two targets in one currency', () => {
        const targets = [{ currency_id: 1, amount: 1 }, { currency_id: 1, amount: 2 }]
        expect(envelopeSchema.safeParse({ ...valid, targets }).success).toBe(false)
    })

    it('refuses a zero amount or cap', () => {
        expect(envelopeSchema.safeParse({ ...valid, targets: [{ currency_id: 1, amount: 0 }] }).success).toBe(false)
        expect(envelopeSchema.safeParse({ ...valid, sources: [{ account_id: 5, cap: 0 }] }).success).toBe(false)
    })

    it('reads an empty cap as no cap', () => {
        const parsed = envelopeSchema.parse({ ...valid, sources: [{ account_id: 5, cap: '' }] })
        expect(parsed.sources[0].cap).toBeNull()
    })
})
