import { describe, expect, it } from 'vitest'
import { escapeHtml } from './html'

describe('escapeHtml', () => {
    it('makes user text safe inside HTML', () => {
        expect(escapeHtml(`<img src=x onerror="a('b')">&`)).toBe('&lt;img src=x onerror=&quot;a(&#39;b&#39;)&quot;&gt;&amp;')
    })
    it('keeps plain text as it is', () => expect(escapeHtml('Vacation · 2026')).toBe('Vacation · 2026'))
})
