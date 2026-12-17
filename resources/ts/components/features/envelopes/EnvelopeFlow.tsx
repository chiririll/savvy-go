import { useMemo, useState } from 'react'
import { ArrowLeft } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import ReactECharts from '@/components/shared/charts/ReactECharts'
import { isNarrowChart, useElementWidth } from '@/hooks/use-element-width'
import { targetPercent } from '@/lib/envelopes/envelopes'
import { focusEnvelope, type EnvelopeFlow as Flow } from '@/lib/envelopes/flow'
import { Button } from '@/components/ui/button'
import { escapeHtml } from '@/lib/format/html'
import { useChartTheme, type ChartTheme } from '@/lib/ui/chart-theme'
import { cn, formatCurrency } from '@/lib/utils'
import type { Currency, EnvelopeList } from '@/types'
import { EnvelopeCurrencyPanel } from './EnvelopeCurrencyPanel'

const ROW_HEIGHT = 44
const MIN_HEIGHT = 200
const MAX_HEIGHT = 640

interface EnvelopeFlowProps {
    list: EnvelopeList
    currencies: Currency[]
}

/**
 * Where the money of the envelopes sits: the source accounts on the left, the open envelopes on the right in
 * priority order, one band per amount an envelope took from an account. One currency at a time, since nothing
 * is converted.
 */
export function EnvelopeFlow({ list, currencies }: EnvelopeFlowProps) {
    const { t } = useTranslation('pages')
    return (
        <EnvelopeCurrencyPanel list={list} currencies={currencies} title={t('envelopes.flow.title')}>
            {(flow, currency) => (flow.envelopes.length > 0 ? <FlowChart flow={flow} currency={currency} /> : null)}
        </EnvelopeCurrencyPanel>
    )
}

interface ChartNode {
    name: string
    depth: 0 | 1
    title: string
    caption: string
    color: string
    dim?: boolean
    /** An envelope's target: the node is this tall even where no account covers it. */
    value?: number
    /** How much of the node is covered, 0 to 100; the rest is drawn empty. */
    covered?: number
}

/** Solid where the bands come in (they stack from the top), a pale outline below for what is still missing. */
function nodeStyle(node: ChartNode) {
    if (node.covered === undefined || node.covered >= 100) {
        return { color: node.color, opacity: node.dim ? 0.5 : 1, borderWidth: 0 }
    }
    const split = node.covered / 100
    const empty = `${node.color}2e`
    return {
        color: {
            type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
            colorStops: [
                { offset: 0, color: node.color },
                { offset: split, color: node.color },
                { offset: split, color: empty },
                { offset: 1, color: empty },
            ],
        },
        borderColor: node.color,
        borderWidth: 1,
        borderType: 'dashed',
    }
}

function FlowChart({ flow: whole, currency }: { flow: Flow; currency?: Currency }) {
    const { t } = useTranslation('pages')
    // Clicking an envelope zooms in on it: only its bands and the accounts that gave to it. `step` counts the zooms,
    // so the chart remounts and plays the zoom animation, growing from where it was clicked.
    const [zoom, setZoom] = useState<{ key: string | null; origin: string; step: number }>({ key: null, origin: '50% 50%', step: 0 })
    const focused = useMemo(() => (zoom.key ? focusEnvelope(whole, zoom.key) : null), [whole, zoom.key])
    const flow = focused ?? whole
    const zoomOut = () => setZoom((current) => ({ key: null, origin: '50% 50%', step: current.step + 1 }))
    const onEvents = useMemo(
        () => ({
            click: (params: { dataType?: string; data?: { name?: string; depth?: number }; event?: { offsetX?: number; offsetY?: number } }) => {
                const name = params.data?.name
                if (params.dataType !== 'node' || params.data?.depth !== 1 || !name) return
                const { offsetX, offsetY } = params.event ?? {}
                const origin = offsetX !== undefined && offsetY !== undefined ? `${offsetX}px ${offsetY}px` : '50% 50%'
                setZoom((current) =>
                    current.key === name
                        ? { key: null, origin: '50% 50%', step: current.step + 1 }
                        : { key: name, origin, step: current.step + 1 },
                )
            },
        }),
        [],
    )
    const theme = useChartTheme()
    const [chartRef, chartWidth] = useElementWidth<HTMLDivElement>()
    const isNarrow = isNarrowChart(chartWidth)
    const fmt = (value: number) => formatCurrency(value, currency)

    const nodes = useMemo(() => flowNodes(flow, theme, t, fmt), [flow, theme, t, currency])
    // Sized by the whole flow, so a zoomed envelope fills the same space.
    const rows = Math.max(whole.accounts.length, whole.envelopes.length)
    const height = Math.min(MAX_HEIGHT, Math.max(MIN_HEIGHT, rows * ROW_HEIGHT + 24))

    const option = useMemo(() => {
        const byName = new Map(nodes.map((node) => [node.name, node]))

        return {
            tooltip: {
                ...theme.tooltip,
                trigger: 'item',
                triggerOn: 'mousemove',
                formatter: (params: { dataType?: string; data: { source?: string; target?: string; value?: number; title?: string; caption?: string } }) => {
                    const { data } = params
                    if (params.dataType === 'edge' && data.source && data.target) {
                        const from = escapeHtml(byName.get(data.source)?.title ?? '')
                        const to = escapeHtml(byName.get(data.target)?.title ?? '')
                        return `${from} → ${to}<br/><strong>${escapeHtml(fmt(data.value ?? 0))}</strong>`
                    }
                    return `${escapeHtml(data.title ?? '')}<br/><strong>${escapeHtml(data.caption ?? '')}</strong>`
                },
            },
            series: [
                {
                    type: 'sankey',
                    // Keep the given order: accounts as listed, envelopes by priority.
                    layoutIterations: 0,
                    nodeAlign: 'justify',
                    emphasis: { focus: 'adjacency' },
                    nodeGap: isNarrow ? 8 : 12,
                    nodeWidth: isNarrow ? 10 : 14,
                    left: isNarrow ? 84 : 140,
                    right: isNarrow ? 84 : 160,
                    top: 8,
                    bottom: 8,
                    label: {
                        fontSize: isNarrow ? 11 : 12,
                        lineHeight: isNarrow ? 14 : 16,
                        color: theme.textStrong,
                        textBorderWidth: 0,
                        ...(isNarrow ? { width: 76, overflow: 'truncate' } : {}),
                        formatter: (params: { data: ChartNode }) => `${params.data.title}\n${params.data.caption}`,
                    },
                    data: nodes.map((node) => ({
                        ...node,
                        itemStyle: nodeStyle(node),
                        label: { position: node.depth === 0 ? 'left' : 'right' },
                    })),
                    links: flow.links.map((link) => ({
                        source: link.source,
                        target: link.target,
                        value: link.amount,
                        lineStyle: {
                            color: byName.get(link.target)?.color ?? theme.text,
                            opacity: 0.4,
                            curveness: 0.5,
                        },
                    })),
                },
            ],
        }
    }, [nodes, flow.links, theme, isNarrow, currency])

    return (
        <div className="space-y-2">
            {focused ? (
                <div className="flex min-w-0 items-center gap-2">
                    <Button type="button" variant="ghost" size="sm" className="h-7 px-2 text-xs" onClick={zoomOut}>
                        <ArrowLeft className="size-3.5" />
                        {t('envelopes.flow.showAll')}
                    </Button>
                    <span className="truncate text-sm font-semibold">{focused.envelopes[0].name}</span>
                </div>
            ) : (
                whole.envelopes.length > 1 && <p className="text-xs text-muted-foreground">{t('envelopes.flow.zoomHint')}</p>
            )}
            <div className="overflow-hidden" style={{ height }}>
                <div
                    key={zoom.step}
                    ref={chartRef}
                    className={cn(
                        zoom.step > 0 && 'motion-safe:animate-in motion-safe:fade-in-0 motion-safe:duration-300 motion-safe:ease-out',
                        zoom.step > 0 && (zoom.key ? 'motion-safe:zoom-in-50' : 'motion-safe:zoom-in-125'),
                    )}
                    style={{ height, transformOrigin: zoom.origin }}
                >
                    {/* Mount once measured so the chart draws in one pass. */}
                    {chartWidth > 0 && (
                        <ReactECharts
                            option={option}
                            notMerge
                            onEvents={onEvents}
                            ariaLabel={t('envelopes.flow.chartLabel', { currency: currency?.code ?? '' })}
                            style={{ height }}
                        />
                    )}
                </div>
            </div>
        </div>
    )
}

/** The left column (accounts, sized by what the envelopes took) and the right one (envelopes by priority, sized by target). */
function flowNodes(flow: Flow, theme: ChartTheme, t: (key: string) => string, fmt: (value: number) => string): ChartNode[] {
    const neutral = theme.isDark ? '#737373' : '#a3a3a3'
    const nodes: ChartNode[] = flow.accounts.map((account) => ({
        name: account.key,
        depth: 0,
        title: account.name,
        caption: account.inactive ? `${fmt(account.assigned)} · ${t('envelopes.inactive')}` : fmt(account.assigned),
        color: neutral,
        dim: account.inactive,
    }))
    for (const envelope of flow.envelopes) {
        nodes.push({
            name: envelope.key,
            depth: 1,
            title: envelope.name,
            caption: envelope.complete ? fmt(envelope.amount) : `${fmt(envelope.filled)} / ${fmt(envelope.amount)}`,
            color: envelope.color,
            value: envelope.amount,
            covered: targetPercent(envelope),
        })
    }
    return nodes
}
