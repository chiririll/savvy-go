import { type CSSProperties, type ReactNode } from 'react'
import { GripVertical } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import {
    DndContext,
    KeyboardSensor,
    PointerSensor,
    closestCenter,
    useSensor,
    useSensors,
    type DragEndEvent,
} from '@dnd-kit/core'
import {
    SortableContext,
    arrayMove,
    sortableKeyboardCoordinates,
    useSortable,
    verticalListSortingStrategy,
} from '@dnd-kit/sortable'
import { restrictToParentElement, restrictToVerticalAxis } from '@dnd-kit/modifiers'
import { CSS } from '@dnd-kit/utilities'
import { FeedEmpty, FeedRowSkeleton } from '@/components/shared'
import { cn } from '@/lib/utils'
import { freeByCurrency } from '@/lib/envelopes/envelopes'
import { envelopeColor } from '@/lib/envelopes/flow'
import { formatCurrency } from '@/lib/utils'
import type { Currency, Envelope, EnvelopeList as EnvelopeListData } from '@/types'
import { EnvelopeRow } from './EnvelopeRow'

interface EnvelopeListProps {
    list?: EnvelopeListData
    currencies: Currency[]
    isLoading?: boolean
    emptyTitle: string
    emptyDescription: string
    emptyAction?: ReactNode
    onEdit?: (envelope: Envelope) => void
    onDelete?: (id: number) => void
    onToggleClosed?: (envelope: Envelope) => void
    /** Called with the envelopes in the new priority order. */
    onReorder?: (envelopes: Envelope[]) => void
    isReadOnly?: boolean
}

type RowProps = Omit<EnvelopeListProps, 'list' | 'isLoading' | 'emptyTitle' | 'emptyDescription' | 'emptyAction' | 'onReorder'> & {
    envelope: Envelope
    list: EnvelopeListData
    color?: string
}

function SortableEnvelopeRow(props: RowProps) {
    const { t } = useTranslation()
    const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
        id: String(props.envelope.id),
    })
    const style: CSSProperties = { transform: CSS.Transform.toString(transform), transition }

    return (
        <div ref={setNodeRef} style={style} className={cn(isDragging && 'relative z-10 opacity-50')}>
            <EnvelopeRow
                {...props}
                dragHandle={
                    <div
                        className="shrink-0"
                        onClick={(event) => event.stopPropagation()}
                        onPointerDown={(event) => event.stopPropagation()}
                    >
                        <button
                            type="button"
                            className={cn(
                                'flex size-8 cursor-grab touch-none items-center justify-center rounded-md',
                                'text-muted-foreground hover:bg-accent hover:text-foreground',
                                'active:cursor-grabbing',
                            )}
                            aria-label={t('actions.reorder')}
                            {...attributes}
                            {...listeners}
                        >
                            <GripVertical className="size-4" />
                        </button>
                    </div>
                }
            />
        </div>
    )
}

/** Money in the source accounts no envelope took, per currency. Nothing is shown when all of it is used. */
function FreeNote({ list, currencies }: { list: EnvelopeListData; currencies: Currency[] }) {
    const { t } = useTranslation('pages')
    const currencyOf = (id: number) => currencies.find((currency) => currency.id === id)
    const free = freeByCurrency(list, (id) => currencyOf(id)?.decimals ?? 2)
    if (free.length === 0) {
        return null
    }
    const amounts = free.map((item) => formatCurrency(item.amount, currencyOf(item.currencyId))).join(' · ')
    return (
        <p className="pb-3 text-sm text-muted-foreground">
            {t('envelopes.freeNote')} <span className="font-mono text-success">{amounts}</span>
        </p>
    )
}

/** Envelopes in priority order: the first one is filled first. Dragging changes the priority. */
export function EnvelopeList({
    list,
    currencies,
    isLoading,
    emptyTitle,
    emptyDescription,
    emptyAction,
    onEdit,
    onDelete,
    onToggleClosed,
    onReorder,
    isReadOnly,
}: EnvelopeListProps) {
    const canReorder = !!onReorder && !isReadOnly
    const sensors = useSensors(
        useSensor(PointerSensor, { activationConstraint: { distance: 8 } }),
        useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
    )
    const envelopes = list?.envelopes ?? []

    const handleDragEnd = (event: DragEndEvent) => {
        const { active, over } = event
        if (!over || active.id === over.id || !onReorder) {
            return
        }
        const from = envelopes.findIndex((envelope) => String(envelope.id) === String(active.id))
        const to = envelopes.findIndex((envelope) => String(envelope.id) === String(over.id))
        if (from < 0 || to < 0) {
            return
        }
        onReorder(arrayMove(envelopes, from, to))
    }

    if (isLoading || !list) {
        return <FeedRowSkeleton />
    }

    if (envelopes.length === 0) {
        return <FeedEmpty title={emptyTitle} description={emptyDescription} action={emptyAction} isReadOnly={isReadOnly} />
    }

    const rows = (
        <div className="divide-y divide-border/60">
            <FreeNote list={list} currencies={currencies} />
            {envelopes.map((envelope, index) => {
                const props = { envelope, list, currencies, color: envelopeColor(index), onEdit, onDelete, onToggleClosed, isReadOnly }
                return canReorder ? (
                    <SortableEnvelopeRow key={envelope.id} {...props} />
                ) : (
                    <EnvelopeRow key={envelope.id} {...props} />
                )
            })}
        </div>
    )

    if (!canReorder) {
        return rows
    }

    return (
        <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            modifiers={[restrictToVerticalAxis, restrictToParentElement]}
            onDragEnd={handleDragEnd}
        >
            <SortableContext
                items={envelopes.map((envelope) => String(envelope.id))}
                strategy={verticalListSortingStrategy}
            >
                {rows}
            </SortableContext>
        </DndContext>
    )
}
