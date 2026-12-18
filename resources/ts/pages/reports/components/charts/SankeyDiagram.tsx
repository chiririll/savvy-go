import { useMemo, useCallback } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router-dom'
import ReactECharts from '@/components/shared/charts/ReactECharts'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { useCategories, useMoneyFlow } from '@/hooks'
import { formatCurrency } from '@/lib/utils'
import type { ReportFilters } from '../../types'
import type { SankeyLink } from '@/api/reports'
import { flowAccountDeltas, flowNodeColor, flowNodeLabel, flowTooltipFormatter, flowTransactionsHref } from './money-flow'
import { useChartTheme } from '@/lib/ui/chart-theme'
import { isNarrowChart, useElementWidth } from '@/hooks/use-element-width'

interface SankeyDiagramProps {
    filters: ReportFilters
}

export function SankeyDiagram({ filters }: SankeyDiagramProps) {
    const { t, i18n } = useTranslation('pages')
    const navigate = useNavigate()
    const theme = useChartTheme()
    const [chartRef, chartWidth] = useElementWidth<HTMLDivElement>()
    const isNarrow = isNarrowChart(chartWidth)
    const { data, isLoading, error } = useMoneyFlow(filters)
    const { data: categories } = useCategories()

    const byName = useMemo(() => new Map(data?.nodes.map((node) => [node.name, node])), [data])
    const sankeyOption = useMemo(() => {
        if (!data || data.nodes.length === 0 || data.links.length === 0) return null

        const categoryColors = new Map(categories?.map(({ id, color }) => [id, color]))
        const deltas = flowAccountDeltas(byName, data.links)
        const fmt = (value: number) => formatCurrency(value, data.currency)
        // Keep the graph IDs for links, and bind the displayed text to each node.
        const nodes = data.nodes.map((node) => ({
            ...node,
            itemStyle: { color: flowNodeColor(node, categoryColors) },
            label: { formatter: () => flowNodeLabel(node, t) },
        }))

        return {
            tooltip: {
                ...theme.tooltip,
                trigger: 'item',
                triggerOn: 'mousemove',
                renderMode: 'html',
                formatter: flowTooltipFormatter(byName, deltas, fmt, t),
            },
            series: [
                {
                    type: 'sankey',
                    layout: 'none',
                    emphasis: {
                        focus: 'adjacency',
                    },
                    nodeAlign: 'justify',
                    lineStyle: {
                        color: 'gradient',
                        curveness: 0.5,
                    },
                    nodeGap: isNarrow ? 8 : 12,
                    nodeWidth: isNarrow ? 12 : 20,
                    left: 8,
                    right: isNarrow ? 84 : '20%',
                    label: {
                        fontSize: isNarrow ? 11 : 13,
                        ...(isNarrow ? { width: 76, overflow: 'truncate' } : {}),
                        color: theme.textStrong,
                        textBorderWidth: 0,
                    },
                    data: nodes,
                    links: data.links,
                },
            ],
        }
    }, [byName, categories, data, t, i18n.language, theme, isNarrow])

    const handleSankeyClick = useCallback(
        ({ data: link }: { data: Partial<SankeyLink> }) => {
            if (link.source === undefined || link.target === undefined) return
            const href = flowTransactionsHref({ source: link.source, target: link.target }, byName, filters)
            if (href) navigate(href)
        },
        [byName, filters, navigate],
    )

    if (error) {
        return (
            <Card>
                <CardContent className="py-8 text-center text-destructive">{t('reports.errors.moneyFlow')}</CardContent>
            </Card>
        )
    }

    return (
        <Card>
            <CardHeader className="pb-2">
                <CardTitle className="text-lg">{t('reports.moneyFlow.title')}</CardTitle>
                <p className="text-sm text-muted-foreground">{t('reports.moneyFlow.subtitle')}</p>
            </CardHeader>
            <CardContent>
                {isLoading ? (
                    <Skeleton className="h-[400px]" />
                ) : !sankeyOption ? (
                    <div className="h-[400px] flex items-center justify-center text-muted-foreground">
                        {data?.hasActivity
                            ? t('reports.moneyFlow.noDrawableFlows')
                            : t('reports.noData')}
                    </div>
                ) : (
                    <div ref={chartRef} style={{ height: 400 }}>
                        {/* Mount once measured so the chart animates in a single pass */}
                        {chartWidth > 0 && (
                            <ReactECharts
                                option={sankeyOption}
                                ariaLabel={t('reports.moneyFlow.title')}
                                style={{ height: 400 }}
                                onEvents={{
                                    click: handleSankeyClick,
                                }}
                            />
                        )}
                    </div>
                )}
            </CardContent>
        </Card>
    )
}
