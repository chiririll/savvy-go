import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'
import { useElementWidth } from '@/hooks/use-element-width'
import { targetPercent } from '@/lib/envelopes/envelopes'
import type { EnvelopeFlow } from '@/lib/envelopes/flow'
import { accountColumns, stripTreemap, treemapTiles, type Placed, type TreemapTile } from '@/lib/envelopes/treemap'
import { cn, formatCurrency } from '@/lib/utils'
import type { Currency, EnvelopeList } from '@/types'
import { EnvelopeCurrencyPanel } from './EnvelopeCurrencyPanel'

const TREEMAP_HEIGHT = 340
const TREEMAP_HEIGHT_NARROW = 260
const NARROW_WIDTH = 520
/** Space between two tiles, px. */
const TILE_GAP = 3
const COLUMNS_HEIGHT = 240
/** A column segment shorter than this (px) has no room for its label. */
const SEGMENT_LABEL_MIN = 18

interface EnvelopeTreemapProps {
    list: EnvelopeList
    currencies: Currency[]
}

/**
 * The open envelopes as tiles sized by their target, in priority order (the first is top-left), and below them the source accounts as columns split by
 * the envelopes that took from them. A solid tile part is covered, a striped one is still missing. One currency
 * at a time: without conversion, areas of two currencies cannot share one scale.
 */
export function EnvelopeTreemap({ list, currencies }: EnvelopeTreemapProps) {
    const { t } = useTranslation('pages')
    return (
        <EnvelopeCurrencyPanel list={list} currencies={currencies} title={t('envelopes.treemap.title')}>
            {(flow, currency) => (
                <div className="space-y-6">
                    <Tiles flow={flow} currency={currency} />
                    <Columns flow={flow} currency={currency} />
                </div>
            )}
        </EnvelopeCurrencyPanel>
    )
}

/** Stripes for the part of a target the accounts do not cover. */
const stripes = (color: string) => ({
    backgroundImage: `repeating-linear-gradient(135deg, color-mix(in oklab, ${color} 38%, transparent) 0 6px, transparent 6px 12px)`,
    boxShadow: `inset 0 0 0 1.5px ${color}`,
})

function Tiles({ flow, currency }: { flow: EnvelopeFlow; currency?: Currency }) {
    const { t } = useTranslation('pages')
    const [ref, width] = useElementWidth<HTMLDivElement>()
    const height = width > 0 && width < NARROW_WIDTH ? TREEMAP_HEIGHT_NARROW : TREEMAP_HEIGHT
    const placed = useMemo(() => stripTreemap(treemapTiles(flow), width, height), [flow, width, height])
    const fmt = (value: number) => formatCurrency(value, currency)

    return (
        <div className="space-y-2">
            <p className="text-xs text-muted-foreground">{t('envelopes.treemap.hint')}</p>
            <div ref={ref} className="relative" style={{ height }}>
                {width > 0 && (
                    <ul aria-label={t('envelopes.treemap.chartLabel', { currency: currency?.code ?? '' })} className="absolute inset-0">
                        {placed.map((tile) => (
                            <li
                                key={tile.key}
                                className="absolute"
                                style={{ left: tile.x, top: tile.y, width: tile.w, height: tile.h, padding: TILE_GAP / 2 }}
                            >
                                <EnvelopeTile tile={tile} fmt={fmt} />
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        </div>
    )
}

/** How much a tile of this size can say. */
function tileDetail(tile: Placed<TreemapTile>): 'full' | 'name' | 'none' {
    if (tile.w >= 96 && tile.h >= 56) return 'full'
    if (tile.w >= 44 && tile.h >= 26) return 'name'
    return 'none'
}

function EnvelopeTile({ tile, fmt }: { tile: Placed<TreemapTile>; fmt: (value: number) => string }) {
    const { t } = useTranslation('pages')
    const covered = targetPercent(tile)
    const detail = tileDetail(tile)
    // The label sits in the larger part, so it has room and a background it can be read on.
    const onCovered = tile.complete || covered >= 50
    const caption = tile.complete ? fmt(tile.amount) : `${fmt(tile.filled)} / ${fmt(tile.amount)}`
    const short = tile.complete ? null : t('envelopes.short', { amount: fmt(tile.shortfall) })
    const name = `${tile.priority} · ${tile.name}`
    const title = [name, caption, short].filter(Boolean).join(' · ')

    const label = (
        <div className="min-w-0 space-y-0.5">
            {detail !== 'none' && <div className="truncate text-sm font-semibold">{name}</div>}
            {detail === 'full' && (
                <>
                    <div className="truncate font-mono text-xs">{caption}</div>
                    {short && <div className="truncate text-xs">{short}</div>}
                </>
            )}
        </div>
    )

    return (
        <div title={title} className="flex h-full min-w-0 flex-col overflow-hidden rounded-lg">
            {!tile.complete && covered < 100 && (
                <div
                    className={cn('min-h-0 text-foreground', !onCovered && 'p-2')}
                    style={{ flex: `${100 - covered} 1 0`, ...stripes(tile.color) }}
                >
                    {!onCovered && label}
                </div>
            )}
            {covered > 0 && (
                <div className="min-h-0 p-2 text-neutral-900" style={{ flex: `${covered} 1 0`, backgroundColor: tile.color }}>
                    {onCovered && label}
                </div>
            )}
        </div>
    )
}

function Columns({ flow, currency }: { flow: EnvelopeFlow; currency?: Currency }) {
    const { t } = useTranslation('pages')
    const { columns, max } = useMemo(() => accountColumns(flow), [flow])
    const fmt = (value: number) => formatCurrency(value, currency)

    if (columns.length === 0 || max <= 0) {
        return null
    }

    return (
        <div className="space-y-2">
            <div className="space-y-0.5">
                <h3 className="text-sm font-semibold">{t('envelopes.treemap.accounts')}</h3>
                <p className="text-xs text-muted-foreground">{t('envelopes.treemap.accountsHint')}</p>
            </div>
            <ul
                aria-label={t('envelopes.treemap.accountsLabel', { currency: currency?.code ?? '' })}
                className="flex items-end justify-center gap-4 border-b border-border px-2"
                style={{ height: COLUMNS_HEIGHT }}
            >
                {columns.map((column) => (
                    <li
                        key={column.key}
                        className={cn('flex min-w-0 max-w-36 flex-1 flex-col-reverse gap-px', column.inactive && 'opacity-60')}
                        style={{ height: (column.total / max) * COLUMNS_HEIGHT }}
                        aria-label={`${column.name}: ${fmt(column.total)}`}
                    >
                        {column.segments.map((segment) => {
                            const px = (segment.amount / max) * COLUMNS_HEIGHT
                            return (
                                <div
                                    key={segment.key}
                                    title={`${segment.name} · ${fmt(segment.amount)}`}
                                    className="flex min-w-0 items-center justify-center overflow-hidden px-1 font-mono text-[11px] text-neutral-900"
                                    style={{ height: px, backgroundColor: segment.color }}
                                >
                                    {px >= SEGMENT_LABEL_MIN && <span className="truncate">{segment.name}</span>}
                                </div>
                            )
                        })}
                    </li>
                ))}
            </ul>
            <ul className="flex justify-center gap-4 px-2">
                {columns.map((column) => (
                    <li key={column.key} className="min-w-0 max-w-36 flex-1 text-center">
                        <div className="truncate text-sm font-semibold">{column.name}</div>
                        <div className="truncate font-mono text-xs text-muted-foreground">{fmt(column.total)}</div>
                        {column.inactive && <div className="truncate text-xs text-muted-foreground">{t('envelopes.inactive')}</div>}
                    </li>
                ))}
            </ul>
        </div>
    )
}
