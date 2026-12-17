import { useTranslation } from 'react-i18next'
import { progressSegments, targetPercent, targetShortfall } from '@/lib/envelopes/envelopes'
import { cn, formatCurrency } from '@/lib/utils'
import type { Currency, Envelope } from '@/types'

/** A part narrower than this share of the bar (percent) has no room for its text; its tooltip still has it. */
const LABEL_MIN_SHARE = 12

interface EnvelopeProgressProps {
    envelope: Envelope
    currencies: Currency[]
    /** The envelope's color in the charts. */
    color?: string
}

/**
 * One full-width bar for the envelope: first what every target has, then what every target still lacks, e.g.
 * `[ EUR have | USD have | EUR left | USD left ]`. Each currency gets an equal share, since amounts in different
 * currencies cannot be added up.
 */
export function EnvelopeProgress({ envelope, currencies, color }: EnvelopeProgressProps) {
    const { t } = useTranslation('pages')
    const currencyOf = (id: number) => currencies.find((candidate) => candidate.id === id)
    const codeOf = (id: number) => currencyOf(id)?.code ?? `#${id}`
    const targets = new Map(envelope.targets.map((target) => [target.currencyId, target]))

    return (
        <div className="mb-2 pl-12 pr-1.5 sm:pl-14">
            <div aria-hidden="true" className="flex h-6 gap-0.5 overflow-hidden rounded-md font-mono text-[11px]">
                {progressSegments(envelope.targets).map((segment) => {
                    const target = targets.get(segment.currencyId)
                    if (!target) return null
                    const currency = currencyOf(segment.currencyId)
                    const filled = segment.kind === 'filled'
                    const amount = filled ? target.filled : targetShortfall(target, currency?.decimals ?? 2)
                    const text = filled
                        ? `${codeOf(segment.currencyId)} ${formatCurrency(amount, currency)}`
                        : t('envelopes.left', { amount: formatCurrency(amount, currency) })

                    return (
                        <div
                            key={`${segment.kind}:${segment.currencyId}`}
                            title={filled ? text : `${codeOf(segment.currencyId)} ${text}`}
                            className={cn(
                                'flex min-w-0 items-center overflow-hidden px-2',
                                filled
                                    ? envelope.closed
                                        ? 'bg-muted-foreground/40 text-foreground'
                                        : 'text-neutral-900'
                                    : 'justify-end bg-muted text-muted-foreground',
                            )}
                            style={{
                                flex: `${segment.share} 1 0`,
                                ...(filled && !envelope.closed ? { backgroundColor: color ?? 'var(--primary)' } : {}),
                            }}
                        >
                            {segment.share >= LABEL_MIN_SHARE && <span className="truncate">{text}</span>}
                        </div>
                    )
                })}
            </div>

            {/* The same, per target, for screen readers. */}
            <ul className="sr-only" aria-label={t('envelopes.targets')}>
                {envelope.targets.map((target) => {
                    const currency = currencyOf(target.currencyId)
                    const percent = targetPercent(target)
                    const label = `${codeOf(target.currencyId)} ${formatCurrency(target.filled, currency)} / ${formatCurrency(target.amount, currency)}`
                    return (
                        <li
                            key={target.currencyId}
                            role="progressbar"
                            aria-label={label}
                            aria-valuemin={0}
                            aria-valuemax={100}
                            aria-valuenow={Math.round(percent)}
                        />
                    )
                })}
            </ul>
        </div>
    )
}
