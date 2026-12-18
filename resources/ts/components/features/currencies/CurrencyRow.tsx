import { RefreshCw, Star } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { FeedRow, FeedStatusBadge, RowActions } from '@/components/shared'
import { currencyTone } from '@/lib/ui/currency-colors'
import { Currency } from '@/types'

interface CurrencyRowProps {
    currency: Currency
    onEdit?: (currency: Currency) => void
    onDelete?: (id: number) => void
    onSetBase?: (id: number) => void
    isSettingBase?: boolean
    isReadOnly?: boolean
    autoUpdated?: boolean
    deleteDisabled?: boolean
    deleteDisabledLabel?: string
}

export function CurrencyRow({
    currency,
    onEdit,
    onDelete,
    onSetBase,
    isSettingBase,
    isReadOnly,
    autoUpdated,
    deleteDisabled,
    deleteDisabledLabel,
}: CurrencyRowProps) {
    const { t } = useTranslation(['common', 'pages'])
    const canEdit = !!onEdit && !isReadOnly
    const canDelete = !!onDelete && !isReadOnly
    const canSetBase = !!onSetBase && !isReadOnly && !currency.isBase
    const rate = currency.isBase ? 1 : currency.rate

    return (
        <FeedRow
            icon={<span className="text-sm font-semibold leading-none">{currency.symbol}</span>}
            iconClassName={currencyTone(currency.code).iconClassName}
            title={currency.name}
            badge={currency.isBase ? (
                <Star
                    className="size-3.5 shrink-0 fill-warning text-warning"
                    aria-label={t('pages:currencies.columns.base')}
                />
            ) : undefined}
            meta={(
                <>
                    <FeedStatusBadge variant="secondary">{currency.code}</FeedStatusBadge>
                    {autoUpdated && !currency.isBase && (
                        <span title={t('pages:currencies.autoUpdated')} className="inline-flex">
                            <FeedStatusBadge variant="outline">
                                <RefreshCw className="mr-1 size-3" />
                                {t('pages:currencies.autoShort')}
                            </FeedStatusBadge>
                        </span>
                    )}
                </>
            )}
            amount={rate.toFixed(6)}
            amountClassName={currency.isBase ? 'text-muted-foreground' : undefined}
            onOpen={canEdit ? () => onEdit(currency) : undefined}
            hasActions={canEdit || canDelete || canSetBase}
            actions={({ menuOpen, setMenuOpen, isMobile }) => (
                <RowActions
                    open={menuOpen}
                    onOpenChange={setMenuOpen}
                    showTrigger={!isMobile}
                    onEdit={canEdit ? () => onEdit(currency) : undefined}
                    onDelete={canDelete ? () => onDelete(currency.id) : undefined}
                    deleteTitle={t('pages:currencies.deleteTitle')}
                    deleteDescription={t('pages:currencies.deleteDescription', { name: currency.name })}
                    deleteDisabled={deleteDisabled}
                    deleteDisabledLabel={deleteDisabledLabel}
                >
                    {canSetBase && (
                        <DropdownMenuItem
                            disabled={isSettingBase}
                            onClick={() => onSetBase(currency.id)}
                        >
                            <Star className="mr-2 size-4" />
                            {t('pages:currencies.setAsBase')}
                        </DropdownMenuItem>
                    )}
                </RowActions>
            )}
        />
    )
}
