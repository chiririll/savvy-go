import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

interface SegmentedProps<T extends string | number> {
    value: T
    options: { value: T; label: ReactNode }[]
    onChange: (value: T) => void
    ariaLabel: string
    className?: string
    buttonClassName?: string
}

/** A small group of toggle buttons where exactly one is pressed. */
export function Segmented<T extends string | number>({ value, options, onChange, ariaLabel, className, buttonClassName }: SegmentedProps<T>) {
    return (
        <div role="group" aria-label={ariaLabel} className={cn('flex gap-1 rounded-lg bg-muted p-0.5', className)}>
            {options.map((option) => (
                <Button
                    key={option.value}
                    type="button"
                    size="sm"
                    variant="ghost"
                    aria-pressed={option.value === value}
                    className={cn('h-7 px-3 text-xs', option.value === value && 'bg-background shadow-sm hover:bg-background', buttonClassName)}
                    onClick={() => onChange(option.value)}
                >
                    {option.label}
                </Button>
            ))}
        </div>
    )
}
