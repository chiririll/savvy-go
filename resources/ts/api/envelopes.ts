import { api } from './client'
import type { Envelope, EnvelopeList } from '@/types'
import type { EnvelopeFormData } from '@/schemas'

const ENDPOINT = '/envelopes'

export const envelopesApi = {
    getAll: () => api.get<EnvelopeList>(ENDPOINT),

    getById: (id: number | string) => api.get<Envelope>(`${ENDPOINT}/${id}`),

    create: (data: EnvelopeFormData) => api.post<Envelope, EnvelopeFormData>(ENDPOINT, data),

    /** Targets and sources, when sent, replace the stored ones. */
    update: (id: number | string, data: Partial<EnvelopeFormData>) =>
        api.patch<Envelope, Partial<EnvelopeFormData>>(`${ENDPOINT}/${id}`, data),

    /** A closed envelope takes nothing; reopening gives it its place back. */
    setClosed: (id: number | string, closed: boolean) =>
        api.patch<Envelope, { closed: boolean }>(`${ENDPOINT}/${id}`, { closed }),

    delete: (id: number | string) => api.delete<void>(`${ENDPOINT}/${id}`),

    /** Highest priority first. */
    reorder: (ids: number[]) => api.post<{ success: boolean }, { ids: number[] }>(`${ENDPOINT}/reorder`, { ids }),
}
