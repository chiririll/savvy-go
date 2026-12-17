import { useId, useLayoutEffect, useMemo, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { cn, formatCurrency } from '@/lib/utils'
import { useActivityHeatmap } from '@/hooks'
import { intlLocale } from '@/lib/i18n/i18n'
import type { ReportFilters } from '../../types'

interface ActivityHeatmapProps {
    filters: ReportFilters
}

const DAYS_PER_WEEK = 7
const MS_PER_DAY = 86_400_000
const WEEKDAY_LABELS = [1, 3, 5]
const parseDay = (date: string) => new Date(`${date}T00:00:00Z`)

const COLOR_RAMP: Array<{ t: number; c: [number, number, number] }> = [
    { t: 0, c: [254, 243, 199] }, // amber-100
    { t: 0.35, c: [253, 224, 71] }, // amber-300
    { t: 0.65, c: [249, 115, 22] }, // orange-500
    { t: 1, c: [239, 68, 68] }, // red-500
]

const GRADIENT_CSS = 'linear-gradient(to right, rgb(254,243,199), rgb(253,224,71), rgb(249,115,22), rgb(239,68,68))'

function colorForValue(value: number, median: number, high: number): string | null {
    if (value <= 0) return null

    const t = value <= median
        ? 0.5 * (value / median)
        : 0.5 + 0.5 * (high === median ? 1 : Math.min(1, (value - median) / (high - median)))
    const lerp = (a: number, b: number, f: number) => Math.round(a + (b - a) * f)

    for (let i = 1; i < COLOR_RAMP.length; i++) {
        if (t <= COLOR_RAMP[i].t) {
            const a = COLOR_RAMP[i - 1]
            const b = COLOR_RAMP[i]
            const f = (t - a.t) / (b.t - a.t)
            return `rgb(${lerp(a.c[0], b.c[0], f)}, ${lerp(a.c[1], b.c[1], f)}, ${lerp(a.c[2], b.c[2], f)})`
        }
    }

    const last = COLOR_RAMP[COLOR_RAMP.length - 1].c
    return `rgb(${last[0]}, ${last[1]}, ${last[2]})`
}


export function ActivityHeatmap({ filters }: ActivityHeatmapProps) {
    const { t } = useTranslation('pages')
    const { data, isLoading, error } = useActivityHeatmap(filters)
    const titleId = useId()
    const scrollRef = useRef<HTMLDivElement>(null)
    const lastDayRef = useRef<HTMLDivElement>(null)
    const locale = intlLocale()

    const calendar = useMemo(() => {
        if (!data || (!data.window && !data.items.length)) return null

        const monthFormat = new Intl.DateTimeFormat(locale, { month: 'short', timeZone: 'UTC' })
        const weekdayFormat = new Intl.DateTimeFormat(locale, { weekday: 'short', timeZone: 'UTC' })
        const dateFormat = new Intl.DateTimeFormat(locale, {
            weekday: 'short', month: 'short', day: 'numeric', year: 'numeric', timeZone: 'UTC',
        })

        // The API returns dates without times. UTC keeps weekdays and day offsets stable across DST.
        const firstDate = parseDay(data.window?.start ?? data.items[0].date)
        const lastDate = parseDay(data.window?.end ?? data.items[data.items.length - 1].date)
        const firstSunday = firstDate.getTime() - firstDate.getUTCDay() * MS_PER_DAY
        const columnFor = (date: Date) => Math.floor((date.getTime() - firstSunday) / MS_PER_DAY / DAYS_PER_WEEK) + 2
        const weekdays = WEEKDAY_LABELS.map((day) => ({ day, label: weekdayFormat.format(firstSunday + day * MS_PER_DAY) }))
        const months = [{ column: columnFor(firstDate), label: monthFormat.format(firstDate) }]
        const month = new Date(firstDate)
        month.setUTCMonth(month.getUTCMonth() + 1, 1)
        for (; month <= lastDate; month.setUTCMonth(month.getUTCMonth() + 1)) {
            months.push({ column: columnFor(month), label: monthFormat.format(month) })
        }

        const futureDays: Array<{ date: string; column: number; row: number }> = []
        if (data.window) {
            // The API returns one item per day through today, even on days without expenses.
            const lastItem = data.items.at(-1)
            const start = parseDay(data.window.selectedStart).getTime()
            const firstFuture = lastItem ? Math.max(start, parseDay(lastItem.date).getTime() + MS_PER_DAY) : start
            const end = parseDay(data.window.selectedEnd).getTime()
            for (let time = firstFuture; time <= end; time += MS_PER_DAY) {
                const date = new Date(time)
                futureDays.push({ date: date.toISOString().slice(0, 10), column: columnFor(date), row: date.getUTCDay() + 2 })
            }
        }

        // Scale daily totals rather than individual transactions, and leave no-spend days out of the scale.
        const positive = data.items.map((item) => item.value).filter((value) => value > 0).sort((a, b) => a - b)
        const median = positive.length
            ? (positive[Math.floor((positive.length - 1) / 2)] + positive[Math.floor(positive.length / 2)]) / 2
            : 0
        const high = positive[Math.ceil(positive.length * 0.95) - 1] ?? 0
        const cells = data.items.map((item) => {
            const date = parseDay(item.date)
            return { ...item, column: columnFor(date), row: date.getUTCDay() + 2, dateLabel: dateFormat.format(date) }
        })

        // A partial first month can share a week with the next month. Prefer the new month's label.
        if (months.length > 1 && months[1].column - months[0].column < 2) months.shift()

        return { cells, months, weekdays, futureDays, median, high, weeks: columnFor(lastDate) - 1 }
    }, [data, locale])

    useLayoutEffect(() => {
        const el = scrollRef.current
        if (!el || !data) return
        const lastDay = lastDayRef.current
        if (data.window && data.window.end !== data.items.at(-1)?.date) {
            // Keep the latest data in view rather than opening on a blank future stretch.
            el.scrollLeft = lastDay ? el.scrollLeft + lastDay.getBoundingClientRect().right - el.getBoundingClientRect().right + 16 : 0
        } else {
            el.scrollLeft = el.scrollWidth - el.clientWidth
        }
    }, [data])

    if (error) {
        return (
            <Card>
                <CardContent className="py-8 text-center text-destructive">{t('reports.errors.heatmap')}</CardContent>
            </Card>
        )
    }

    return (
        <Card className="flex min-w-0 flex-col">
            <CardHeader className="pb-3">
                <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                    <div className="min-w-0">
                        <CardTitle id={titleId} className="text-lg">{t('reports.heatmap.title')}</CardTitle>
                        <p className="text-sm text-muted-foreground">{t('reports.heatmap.subtitle')}</p>
                    </div>
                    {calendar && (
                        <div className="flex items-center gap-1.5 text-xs text-muted-foreground">
                            <span>{t('reports.heatmap.less')}</span>
                            <div className="h-2.5 w-20 rounded-sm" style={{ background: GRADIENT_CSS }} />
                            <span>{t('reports.heatmap.more')}</span>
                        </div>
                    )}
                </div>
            </CardHeader>
            <CardContent className="flex-1 flex flex-col min-h-0">
                {isLoading ? (
                    <Skeleton className="flex-1 min-h-[220px]" />
                ) : !calendar || !data ? (
                    <div className="flex-1 min-h-[220px] flex items-center justify-center text-muted-foreground">
                        {t('reports.noData')}
                    </div>
                ) : (
                    <div ref={scrollRef} role="region" aria-labelledby={titleId} tabIndex={0} className="overflow-x-auto">
                        <div
                            className="mx-auto grid w-max gap-[3px] py-1 pl-1 text-xs text-muted-foreground"
                            style={{
                                gridTemplateColumns: `max-content repeat(${calendar.weeks}, 14px)`,
                                gridTemplateRows: `auto repeat(${DAYS_PER_WEEK}, 14px)`,
                            }}
                        >
                            {calendar.months.map(({ column, label }) => {
                                const nearEnd = column >= calendar.weeks
                                return (
                                    <span
                                        key={column}
                                        className={cn('whitespace-nowrap', nearEnd ? 'w-full min-w-max justify-self-end' : 'w-max')}
                                        style={{ gridColumn: nearEnd ? `${column} / -1` : column, gridRow: 1 }}
                                    >
                                        {label}
                                    </span>
                                )
                            })}
                            <div className="sticky left-0 z-20 col-start-1 row-span-8 row-start-1 grid grid-rows-subgrid bg-card pr-2">
                                {calendar.weekdays.map(({ day, label }) => (
                                    <span key={day} className="flex items-center" style={{ gridRow: day + 2 }}>
                                        {label}
                                    </span>
                                ))}
                            </div>

                            {calendar.futureDays.map(({ date, column, row }) => (
                                <span
                                    key={date}
                                    aria-hidden="true"
                                    data-future-date={date}
                                    className="rounded-[2px] bg-muted"
                                    style={{ gridColumn: column, gridRow: row }}
                                />
                            ))}
                            {calendar.cells.map((cell, index) => {
                                const color = colorForValue(cell.value, calendar.median, calendar.high)
                                return (
                                    <Tooltip key={cell.date}>
                                        <TooltipTrigger asChild>
                                            <div
                                                ref={index === calendar.cells.length - 1 ? lastDayRef : undefined}
                                                data-date={cell.date}
                                                style={{
                                                    backgroundColor: color ?? undefined,
                                                    gridColumn: cell.column,
                                                    gridRow: cell.row,
                                                }}
                                                className={cn(
                                                    'size-full rounded-[2px] cursor-default transition-colors',
                                                    'hover:ring-2 hover:ring-ring hover:ring-offset-1 hover:z-10',
                                                    color ? '' : 'bg-muted',
                                                )}
                                            />
                                        </TooltipTrigger>
                                        <TooltipContent side="top" className="text-center">
                                            <p className="font-medium">{cell.dateLabel}</p>
                                            {cell.value > 0 ? (
                                                <>
                                                    <p className="font-semibold">
                                                        {formatCurrency(cell.value, data.currency)}
                                                    </p>
                                                    <p className="opacity-70">
                                                        {t('reports.heatmap.transactions', { count: cell.count })}
                                                    </p>
                                                </>
                                            ) : (
                                                <p className="opacity-70">{t('reports.heatmap.noExpenses')}</p>
                                            )}
                                        </TooltipContent>
                                    </Tooltip>
                                )
                            })}
                        </div>
                    </div>
                )}
            </CardContent>
        </Card>
    )
}
