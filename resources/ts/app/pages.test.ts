import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { mainItems } from '@/components/layout/nav-items'
import { pages } from './pages'

// router.tsx is read as text: importing it would load the whole app, which needs a browser.
const router = readFileSync(new URL('./router.tsx', import.meta.url), 'utf8')

describe('pages', () => {
    it('lists Envelopes next to Budgets as a separate main page', () => {
        expect(pages.envelopes).toEqual({ path: '/envelopes', scope: 'space' })
        const budgetsIndex = mainItems.findIndex(({ to }) => to === pages.budgets.path)
        expect(budgetsIndex).toBeGreaterThanOrEqual(0)
        expect(mainItems[budgetsIndex + 1]).toMatchObject({ to: pages.envelopes.path, labelKey: 'envelopes' })
    })

    it('redirects the former Envelopes URL to the new page', () => {
        expect(router).toMatch(/path: 'budgets\/envelopes',\s+element: <Navigate to=\{pages\.envelopes\.path\} replace \/>/)
    })

    it('are all routed', () => {
        const missing = Object.keys(pages).filter((name) => !new RegExp(String.raw`pages\.${name}\b`).test(router))
        expect(missing, 'pages that router.tsx does not use').toEqual([])
    })

    it('are the only routes with their own path, besides redirects', () => {
        const literal = router
            .split('\n')
            .filter((line) => /\bpath: '/.test(line) && !/Navigate|Redirect|path: '\*'/.test(line))
        expect(literal, 'routes written out in router.tsx; add them to app/pages.ts').toEqual([])
    })
})
