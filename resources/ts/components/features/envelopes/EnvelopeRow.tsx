import { useState, type ReactNode } from 'react'
import { Lock, LockOpen, Mail } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { FeedRow, FeedStatusBadge, RowActions } from '@/components/shared'
import type { Currency, Envelope, EnvelopeList } from '@/types'
import { EnvelopeDetails } from './EnvelopeDetails'
import { EnvelopeProgress } from './EnvelopeProgress'

interface EnvelopeRowProps {
    envelope: Envelope
    list: EnvelopeList
    currencies: Currency[]
    /** The envelope's color in the flow chart. */
    color?: string
    onEdit?: (envelope: Envelope) => void
    onDelete?: (id: number) => void
    onToggleClosed?: (envelope: Envelope) => void
    isReadOnly?: boolean
    dragHandle?: ReactNode
}

export function EnvelopeRow({
    envelope,
    list,
    currencies,
    color,
    onEdit,
    onDelete,
    onToggleClosed,
    isReadOnly,
    dragHandle,
}: EnvelopeRowProps) {
    const { t } = useTranslation('pages')
    const [open, setOpen] = useState(false)
    const canEdit = !!onEdit && !isReadOnly
    const canDelete = !!onDelete && !isReadOnly
    const canClose = !!onToggleClosed && !isReadOnly
    const complete = envelope.targets.filter((target) => target.complete).length

    return (
        <div className="min-w-0">
            <FeedRow
                leading={dragHandle}
                icon={<Mail className="size-4" />}
                iconClassName="bg-info/15 text-info"
                iconColor={envelope.closed ? null : color}
                title={envelope.name}
                badge={
                    envelope.closed ? (
                        <FeedStatusBadge variant="outline">{t('envelopes.closed')}</FeedStatusBadge>
                    ) : envelope.complete ? (
                        <FeedStatusBadge variant="secondary">{t('envelopes.complete')}</FeedStatusBadge>
                    ) : undefined
                }
                subtitle={t('envelopes.completeOf', { done: complete, total: envelope.targets.length })}
                muted={envelope.closed}
                onOpen={() => setOpen((value) => !value)}
                hasActions={canEdit || canDelete || canClose}
                actions={({ menuOpen, setMenuOpen, isMobile }) => (
                    <RowActions
                        open={menuOpen}
                        onOpenChange={setMenuOpen}
                        showTrigger={!isMobile}
                        onEdit={canEdit ? () => onEdit(envelope) : undefined}
                        onDelete={canDelete ? () => onDelete(envelope.id) : undefined}
                        deleteTitle={t('envelopes.deleteTitle')}
                        deleteDescription={t('envelopes.deleteDescription')}
                    >
                        {canClose && (
                            <DropdownMenuItem onClick={() => onToggleClosed(envelope)}>
                                {envelope.closed ? <LockOpen className="mr-2 size-4" /> : <Lock className="mr-2 size-4" />}
                                {envelope.closed ? t('envelopes.reopen') : t('envelopes.close')}
                            </DropdownMenuItem>
                        )}
                    </RowActions>
                )}
                below={<EnvelopeProgress envelope={envelope} currencies={currencies} color={color} />}
            />
            {open && <EnvelopeDetails envelope={envelope} list={list} currencies={currencies} />}
        </div>
    )
}
