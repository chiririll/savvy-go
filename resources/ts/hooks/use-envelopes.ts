import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { envelopesApi } from '@/api'
import type { EnvelopeFormData } from '@/schemas'
import type { EnvelopeList } from '@/types'
import i18n from '@/lib/i18n/i18n'
import { getApiErrorMessage } from '@/lib/api/api-error'

const QUERY_KEY = ['envelopes']

/** Envelopes follow the balances, so whatever moves money makes them stale. */
export function useEnvelopes({ enabled = true }: { enabled?: boolean } = {}) {
    return useQuery({
        queryKey: QUERY_KEY,
        queryFn: () => envelopesApi.getAll(),
        enabled,
    })
}

/** The envelope mutations: a validation message of the server (a target without a source) is shown as it is. */
function useEnvelopeMutation<TVariables, TData>(
    mutationFn: (variables: TVariables) => Promise<TData>,
    success: string,
    failure: string,
) {
    const queryClient = useQueryClient()
    return useMutation({
        mutationFn,
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: QUERY_KEY })
            toast.success(success)
        },
        onError: (error: unknown) => {
            toast.error(getApiErrorMessage(error, failure))
        },
    })
}

export function useCreateEnvelope() {
    return useEnvelopeMutation(
        (data: EnvelopeFormData) => envelopesApi.create(data),
        i18n.t('toasts.envelope.created'),
        i18n.t('toasts.envelope.createFailed'),
    )
}

export function useUpdateEnvelope() {
    return useEnvelopeMutation(
        ({ id, data }: { id: string | number; data: Partial<EnvelopeFormData> }) => envelopesApi.update(id, data),
        i18n.t('toasts.envelope.updated'),
        i18n.t('toasts.envelope.updateFailed'),
    )
}

export function useSetEnvelopeClosed() {
    return useEnvelopeMutation(
        ({ id, closed }: { id: number; closed: boolean }) => envelopesApi.setClosed(id, closed),
        i18n.t('toasts.envelope.updated'),
        i18n.t('toasts.envelope.updateFailed'),
    )
}

export function useDeleteEnvelope() {
    return useEnvelopeMutation(
        (id: string | number) => envelopesApi.delete(id),
        i18n.t('toasts.envelope.deleted'),
        i18n.t('toasts.envelope.deleteFailed'),
    )
}

export function useReorderEnvelopes() {
    const queryClient = useQueryClient()

    return useMutation({
        mutationFn: (ids: number[]) => envelopesApi.reorder(ids),
        onMutate: async (ids) => {
            await queryClient.cancelQueries({ queryKey: QUERY_KEY })
            const previous = queryClient.getQueryData<EnvelopeList>(QUERY_KEY)
            if (previous) {
                const byId = new Map(previous.envelopes.map((envelope) => [envelope.id, envelope]))
                const reordered = ids.flatMap((id) => byId.get(id) ?? [])
                const rest = previous.envelopes.filter((envelope) => !ids.includes(envelope.id))
                queryClient.setQueryData<EnvelopeList>(QUERY_KEY, { ...previous, envelopes: [...reordered, ...rest] })
            }
            return { previous }
        },
        onError: (error, _ids, context) => {
            if (context?.previous) {
                queryClient.setQueryData(QUERY_KEY, context.previous)
            }
            toast.error(getApiErrorMessage(error, i18n.t('toasts.envelope.updateFailed')))
        },
        onSettled: () => {
            queryClient.invalidateQueries({ queryKey: QUERY_KEY })
        },
    })
}
