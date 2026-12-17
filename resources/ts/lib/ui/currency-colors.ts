// The badge uses theme-aware utility classes. ECharts needs a concrete color
// for interpolating and highlighting Sankey links, so each tone has a chart swatch.
const TONES = [
    { iconClassName: 'bg-success/15 text-success', chartColor: '#15803d' },
    { iconClassName: 'bg-info/15 text-info', chartColor: '#2563eb' },
    { iconClassName: 'bg-warning/15 text-warning', chartColor: '#b45309' },
    { iconClassName: 'bg-purple-100 text-purple-600 dark:bg-purple-950/40', chartColor: '#9333ea' },
    { iconClassName: 'bg-destructive/15 text-destructive', chartColor: '#dc2626' },
    { iconClassName: 'bg-sky-100 text-sky-600 dark:bg-sky-950/40', chartColor: '#0284c7' },
    { iconClassName: 'bg-warning/15 text-warning', chartColor: '#b45309' },
    { iconClassName: 'bg-teal-100 text-teal-600 dark:bg-teal-950/40', chartColor: '#0d9488' },
    { iconClassName: 'bg-rose-100 text-rose-600 dark:bg-rose-950/40', chartColor: '#e11d48' },
    { iconClassName: 'bg-indigo-100 text-indigo-600 dark:bg-indigo-950/40', chartColor: '#4f46e5' },
] as const

const KNOWN_TONES = new Map<string, (typeof TONES)[number]>([
    ['USD', TONES[0]], ['EUR', TONES[1]], ['GBP', TONES[9]], ['JPY', TONES[4]],
    ['CNY', TONES[4]], ['RUB', TONES[5]], ['CHF', TONES[4]], ['CAD', TONES[4]],
    ['AUD', TONES[6]], ['NZD', TONES[6]], ['KRW', TONES[1]], ['INR', TONES[6]],
    ['BRL', TONES[0]], ['TRY', TONES[4]], ['KZT', TONES[5]], ['UAH', TONES[6]],
    ['PLN', TONES[8]], ['CZK', TONES[1]], ['SEK', TONES[5]], ['NOK', TONES[1]],
    ['DKK', TONES[4]], ['BTC', TONES[2]], ['ETH', TONES[3]], ['USDT', TONES[7]],
])

export function currencyTone(code: string) {
    const normalized = code.toUpperCase()
    const known = KNOWN_TONES.get(normalized)
    if (known) return known
    const hash = [...normalized].reduce((sum, char) => sum + char.charCodeAt(0), 0)
    return TONES[hash % TONES.length]
}
