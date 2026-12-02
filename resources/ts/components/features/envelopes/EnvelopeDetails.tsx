import { useTranslation } from 'react-i18next'
import { formatCurrency } from '@/lib/utils'
import { takenByHigher, targetHasSource, targetShortfall } from '@/lib/envelopes/envelopes'
import type { Currency, Envelope, EnvelopeList, EnvelopeTarget } from '@/types'

interface EnvelopeDetailsProps {
    envelope: Envelope
    list: EnvelopeList
    currencies: Currency[]
}

/** Where the money of an envelope comes from, and for a short target, who took what it could have used. */
export function EnvelopeDetails({ envelope, list, currencies }: EnvelopeDetailsProps) {
    const { t } = useTranslation('pages')
    const accounts = new Map(list.accounts.map((account) => [account.id, account]))
    const currencyOf = (id: number) => currencies.find((currency) => currency.id === id)

    return (
        <div className="space-y-3 pb-3 pl-12 pr-1.5 text-sm sm:pl-14">
            {envelope.targets.map((target) => (
                <TargetDetails
                    key={target.currencyId}
                    envelope={envelope}
                    target={target}
                    list={list}
                    currency={currencyOf(target.currencyId)}
                    accountName={(id) => accounts.get(id)?.name ?? `#${id}`}
                    inactive={(id) => accounts.get(id)?.isActive === false}
                />
            ))}
            {envelope.closed && <p className="text-xs text-muted-foreground">{t('envelopes.closedHint')}</p>}
        </div>
    )
}

function TargetDetails({
    envelope,
    target,
    list,
    currency,
    accountName,
    inactive,
}: {
    envelope: Envelope
    target: EnvelopeTarget
    list: EnvelopeList
    currency?: Currency
    accountName: (id: number) => string
    inactive: (id: number) => boolean
}) {
    const { t } = useTranslation('pages')
    const sources = envelope.sources.filter(
        (source) => list.accounts.find((account) => account.id === source.accountId)?.currencyId === target.currencyId,
    )
    const takes = new Map(target.takes.map((take) => [take.accountId, take.amount]))
    const short = !envelope.closed && !target.complete
    const taken = short ? takenByHigher(list, envelope, target) : []
    const fmt = (value: number) => formatCurrency(value, currency)

    return (
        <div className="space-y-1">
            <p className="font-medium">{currency?.code}</p>
            {!targetHasSource(list, envelope, target) ? (
                <p className="text-destructive">{t('envelopes.noSource')}</p>
            ) : (
                <ul className="space-y-0.5">
                    {sources.map((source) => (
                        <li key={source.accountId} className="flex justify-between gap-2">
                            <span className="min-w-0 truncate text-muted-foreground">
                                {accountName(source.accountId)}
                                {inactive(source.accountId) && ` · ${t('envelopes.inactive')}`}
                                {source.cap != null && ` · ${t('envelopes.cap', { amount: fmt(source.cap) })}`}
                            </span>
                            <span className="font-mono">{fmt(takes.get(source.accountId) ?? 0)}</span>
                        </li>
                    ))}
                </ul>
            )}
            {short && targetHasSource(list, envelope, target) && (
                <div className="text-xs text-muted-foreground">
                    <p>{t('envelopes.short', { amount: fmt(targetShortfall(target, currency?.decimals ?? 2)) })}</p>
                    {taken.map((take, index) => (
                        <p key={index}>
                            {t('envelopes.tookFrom', {
                                name: take.envelopeName,
                                amount: fmt(take.amount),
                                account: accountName(take.accountId),
                            })}
                        </p>
                    ))}
                </div>
            )}
        </div>
    )
}
