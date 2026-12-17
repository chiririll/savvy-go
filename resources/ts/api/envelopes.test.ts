import type { InternalAxiosRequestConfig } from 'axios'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'

import { envelopesApi } from './envelopes'
import { apiClient } from './client'

interface Call { method?: string; url?: string; body: unknown }

let calls: Call[] = []
const adapter = apiClient.defaults.adapter

beforeEach(() => {
    calls = []
    apiClient.defaults.adapter = async (config: InternalAxiosRequestConfig) => {
        calls.push({ method: config.method, url: config.url, body: config.data ? JSON.parse(config.data) : undefined })
        return { data: { data: {} }, status: 200, statusText: 'OK', headers: {}, config }
    }
})

afterEach(() => {
    apiClient.defaults.adapter = adapter
})

describe('envelopesApi', () => {
    it('lists on /envelopes', async () => {
        await envelopesApi.getAll()
        expect(calls[0]).toMatchObject({ method: 'get', url: '/envelopes' })
    })

    it('closes with a body of only closed', async () => {
        await envelopesApi.setClosed(3, true)
        expect(calls[0]).toMatchObject({ method: 'patch', url: '/envelopes/3', body: { closed: true } })
    })

    it('reorders with the ids, highest priority first', async () => {
        await envelopesApi.reorder([2, 1])
        expect(calls[0]).toMatchObject({ method: 'post', url: '/envelopes/reorder', body: { ids: [2, 1] } })
    })
})
