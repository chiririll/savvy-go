
import { useTranslation } from 'react-i18next'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { testIdSelect } from '@/lib/test-id'
import type { ReportFilters } from '../../types'
import type { CalendarSelection } from '../../calendar-periods'
import { intlLocale } from '@/lib/i18n/i18n'
import { parseDateKey } from '@/lib/format/dates'

interface OptionSelectProps {
    value: string
    options: { value: string; label: string }[]
    onChange: (value: string) => void
    widthClass: string
    placeholder?: string
}

function OptionSelect({ value, options, onChange, widthClass, placeholder }: OptionSelectProps) {
    const { t } = useTranslation('pages')
    return (
        <Select value={value} onValueChange={onChange} disabled={options.length === 0}>
            <SelectTrigger aria-label={t('reports.filters.period')} className={widthClass} {...testIdSelect('global-period-value')}>
                <SelectValue placeholder={placeholder} />
            </SelectTrigger>
            <SelectContent>
                {options.map((opt) => (
                    <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    )
}

interface PeriodSelectorProps {
    filters: ReportFilters
    calendar?: CalendarSelection
    placeholder?: string
    onFilterChange: <K extends keyof ReportFilters>(key: K, value: ReportFilters[K]) => void
}

const periodWidths = { month: 'md:w-[180px]', quarter: 'md:w-[140px]', year: 'md:w-[100px]' }

// The picker that goes with the chosen period type.
export function PeriodSelector({ filters, calendar, placeholder, onFilterChange }: PeriodSelectorProps) {
    const { t } = useTranslation('pages')
    if (calendar) {
        const { period, field, options, value } = calendar
        const monthFormat = period === 'month'
            ? new Intl.DateTimeFormat(intlLocale(), { month: 'long', year: 'numeric' })
            : null
        const labels = options.map((item) => {
            if (monthFormat) {
                const label = monthFormat.format(parseDateKey(`${item}-01`))
                return { value: item, label }
            }
            if (period === 'quarter') {
                const [year, q] = item.split('-Q')
                return { value: item, label: t('reports.filters.quarterLabel', { q, year }) }
            }
            return { value: item, label: item }
        })
        const widthClass = `w-full ${value ? periodWidths[period] : 'md:w-auto md:min-w-[180px]'}`
        return (
            <OptionSelect
                value={value}
                options={labels}
                onChange={(val) => onFilterChange(field, val)}
                widthClass={widthClass}
                placeholder={placeholder}
            />
        )
    }

    switch (filters.periodType) {
        case 'custom':
            return (
                <div className="flex flex-col md:flex-row items-stretch md:items-center gap-2">
                    <Input
                        type="date"
                        aria-label={t('transactions.dateFrom')}
                        value={filters.customStartDate}
                        onChange={(e) => onFilterChange('customStartDate', e.target.value)}
                        className="w-full md:w-[140px]"
                    />
                    <span className="text-muted-foreground text-center hidden md:block">—</span>
                    <Input
                        type="date"
                        aria-label={t('transactions.dateTo')}
                        value={filters.customEndDate}
                        onChange={(e) => onFilterChange('customEndDate', e.target.value)}
                        className="w-full md:w-[140px]"
                    />
                </div>
            )
        default:
            return null
    }
}
