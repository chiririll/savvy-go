import { z } from 'zod'
import i18n from '@/lib/i18n/i18n'

export const envelopeSchema = z.object({
    name: z.string()
        .min(2, i18n.t('validation.minChars', { count: 2 }))
        .max(100, i18n.t('validation.maxChars', { count: 100 })),

    targets: z.array(z.object({
        currency_id: z.coerce.number().int().positive(i18n.t('validation.selectCurrency')),
        amount: z.coerce.number().positive(i18n.t('validation.amountGreaterThanZero')),
    }))
        .min(1, i18n.t('validation.envelopeTarget'))
        .refine(
            (targets) => new Set(targets.map((target) => target.currency_id)).size === targets.length,
            i18n.t('validation.envelopeTargetCurrency'),
        ),

    sources: z.array(z.object({
        account_id: z.coerce.number().int().positive(i18n.t('validation.selectAccount')),
        cap: z.preprocess(
            (value) => (value === '' || value === undefined ? null : value),
            z.coerce.number().positive(i18n.t('validation.amountGreaterThanZero')).nullable(),
        ),
    }))
        .min(1, i18n.t('validation.envelopeSource')),
})

export type EnvelopeFormData = z.infer<typeof envelopeSchema>
