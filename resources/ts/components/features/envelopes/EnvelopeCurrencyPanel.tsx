import { useMemo, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { envelopeFlow, flowCurrencies, type EnvelopeFlow } from '@/lib/envelopes/flow'
import { cn, formatCurrency } from '@/lib/utils'
import type { Currency, EnvelopeList } from '@/types'
import { Segmented } from './Segmented'

interface EnvelopeCurrencyPanelProps {
    list: EnvelopeList
    currencies: Currency[]
    title: string
    /** Draws the body for one currency. */
    children: (flow: EnvelopeFlow, currency: Currency | undefined) => ReactNode
}

/**
 * The frame of the charts: a title, a currency switch and the totals of that currency. Nothing is converted,
 * so the charts show one currency at a time.
 */
export function EnvelopeCurrencyPanel({ list, currencies, title, children }: EnvelopeCurrencyPanelProps) {
    const { t } = useTranslation('pages')
    const available = flowCurrencies(list)
    const [picked, setPicked] = useState<number | null>(null)
    const currencyId = picked !== null && available.includes(picked) ? picked : available[0]
    const currency = currencies.find((candidate) => candidate.id === currencyId)

    const flow = useMemo(
        () => (currencyId === undefined ? null : envelopeFlow(list, currencyId, currency?.decimals ?? 2)),
        [list, currencyId, currency?.decimals],
    )

    if (!flow || currencyId === undefined) {
        return <p className="py-8 text-center text-sm text-muted-foreground">{t('envelopes.views.noOpen')}</p>
    }

    const fmt = (value: number) => formatCurrency(value, currency)

    return (
        <section aria-label={title} className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <h2 className="text-sm font-semibold">{title}</h2>
                {available.length > 1 && (
                    <Segmented
                        value={currencyId}
                        onChange={setPicked}
                        ariaLabel={t('envelopes.flow.currency')}
                        buttonClassName="font-mono"
                        options={available.map((id) => ({
                            value: id,
                            label: currencies.find((candidate) => candidate.id === id)?.code ?? `#${id}`,
                        }))}
                    />
                )}
            </div>

            <dl className="grid grid-cols-2 gap-2">
                <Total label={t('envelopes.flow.assigned')} value={fmt(flow.totals.assigned)} />
                <Total
                    label={t('envelopes.flow.missing')}
                    value={fmt(flow.totals.missing)}
                    className={flow.totals.missing > 0 ? 'text-warning' : undefined}
                />
            </dl>

            {children(flow, currency)}
        </section>
    )
}

function Total({ label, value, className }: { label: string; value: string; className?: string }) {
    return (
        <div className="min-w-0 rounded-lg border px-3 py-2">
            <dt className="truncate text-xs text-muted-foreground">{label}</dt>
            <dd className={cn('truncate font-mono text-sm font-semibold sm:text-base', className)}>{value}</dd>
        </div>
    )
}
