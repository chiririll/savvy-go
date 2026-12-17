import type { EnvelopeFlow } from './flow'

/*
 * Geometry for the envelope treemap and the account columns.
 *
 * Money stays exact: every amount in these types is the one the flow already holds. The `weight` of a tile and
 * the sizes computed from it are only for drawing and never turn back into an amount.
 */

export interface Rect {
    x: number
    y: number
    w: number
    h: number
}

export type Placed<T> = T & Rect

/**
 * Ordered strip treemap (Bederson, Shneiderman, Wattenberg): tiles of an area proportional to `weight`, kept in the
 * input order. They read like text, left to right in rows from the top, so the first item is top-left. A row takes
 * the next item while that makes its tiles closer to square on average. Items without weight are left out.
 */
export function stripTreemap<T extends { weight: number }>(items: T[], width: number, height: number): Placed<T>[] {
    if (width <= 0 || height <= 0) return []
    const kept = items.filter((item) => item.weight > 0)
    const total = kept.reduce((sum, item) => sum + item.weight, 0)
    if (total <= 0) return []
    const scale = (width * height) / total
    const area = (item: T) => item.weight * scale

    // The mean aspect ratio of a row's tiles when the row spans the whole width.
    const meanAspect = (row: T[]) => {
        const rowHeight = row.reduce((sum, item) => sum + area(item), 0) / width
        const ratios = row.map((item) => {
            const tileWidth = area(item) / rowHeight
            return Math.max(tileWidth / rowHeight, rowHeight / tileWidth)
        })
        return ratios.reduce((sum, ratio) => sum + ratio, 0) / ratios.length
    }

    const rows: T[][] = []
    let row: T[] = []
    for (const item of kept) {
        if (row.length === 0 || meanAspect([...row, item]) <= meanAspect(row)) {
            row.push(item)
        } else {
            rows.push(row)
            row = [item]
        }
    }
    rows.push(row)

    const out: Placed<T>[] = []
    let y = 0
    rows.forEach((items, rowIndex) => {
        // The last row and the last tile of a row take what is left, so float sums cannot leave a gap.
        const rowHeight = rowIndex === rows.length - 1 ? height - y : items.reduce((sum, item) => sum + area(item), 0) / width
        let x = 0
        items.forEach((item, index) => {
            const tileWidth = index === items.length - 1 ? width - x : area(item) / rowHeight
            out.push({ ...item, x, y, w: tileWidth, h: rowHeight })
            x += tileWidth
        })
        y += rowHeight
    })
    return out
}

export interface TreemapTile {
    key: string
    /** The envelope's place in the whole list, from 1. */
    priority: number
    name: string
    color: string
    /** The target. Major units; drawing size only. */
    weight: number
    /** The target and what the accounts cover of it, exact. */
    amount: number
    filled: number
    shortfall: number
    complete: boolean
}

/** One tile per open envelope with a target in the flow's currency. */
export function treemapTiles(flow: EnvelopeFlow): TreemapTile[] {
    return flow.envelopes.map((envelope) => ({
        key: envelope.key,
        priority: envelope.priority,
        name: envelope.name,
        color: envelope.color,
        weight: envelope.amount,
        amount: envelope.amount,
        filled: envelope.filled,
        shortfall: envelope.shortfall,
        complete: envelope.complete,
    }))
}

export interface ColumnSegment {
    key: string
    name: string
    color: string
    /** Major units of the flow's currency. */
    amount: number
}

export interface AccountColumn {
    key: string
    name: string
    inactive: boolean
    /** What the envelopes took from the account, exact: the column's height. */
    total: number
    balance: number
    /** From the bottom: the envelopes in priority order. */
    segments: ColumnSegment[]
}

/** One column per source account: what each envelope took from it. `max` is the tallest total. */
export function accountColumns(flow: EnvelopeFlow): { columns: AccountColumn[]; max: number } {
    const envelopes = new Map(flow.envelopes.map((envelope) => [envelope.key, envelope]))
    const columns = flow.accounts.map((account): AccountColumn => {
        const segments: ColumnSegment[] = []
        for (const link of flow.links) {
            const envelope = envelopes.get(link.target)
            if (link.source !== account.key || !envelope) continue
            segments.push({ key: `${account.key}:${envelope.key}`, name: envelope.name, color: envelope.color, amount: link.amount })
        }
        return {
            key: account.key,
            name: account.name,
            inactive: account.inactive,
            total: account.assigned,
            balance: account.balance,
            segments,
        }
    })
    return { columns, max: columns.reduce((max, column) => Math.max(max, column.total), 0) }
}
