import { useTranslation } from 'react-i18next'
import { Page, PageHeader } from '@/components/shared'
import { BudgetsTabs } from '@/components/features/budgets'
import { EnvelopeFormDialog, EnvelopeList } from '@/components/features/envelopes'
import {
    useCreateEnvelope,
    useCurrencies,
    useDeleteEnvelope,
    useEnvelopes,
    useReorderEnvelopes,
    useResourceFormDialog,
    useSetEnvelopeClosed,
    useUpdateEnvelope,
} from '@/hooks'
import { useReadOnly } from '@/components/providers/ReadOnlyProvider'
import type { Envelope } from '@/types'
import type { EnvelopeFormData } from '@/schemas'

/** The Envelopes tab of the Budgets section: money in the accounts marked for a purpose. */
export default function EnvelopesPage() {
    const { t } = useTranslation('pages')
    const { data: list, isLoading } = useEnvelopes()
    const { data: currencies = [] } = useCurrencies()
    const createEnvelope = useCreateEnvelope()
    const updateEnvelope = useUpdateEnvelope()
    const deleteEnvelope = useDeleteEnvelope()
    const setClosed = useSetEnvelopeClosed()
    const reorder = useReorderEnvelopes()
    const isReadOnly = useReadOnly()
    const form = useResourceFormDialog<Envelope, EnvelopeFormData>({
        items: list?.envelopes ?? [],
        isLoading,
        create: createEnvelope,
        update: updateEnvelope,
    })

    return (
        <Page title={t('envelopes.title')}>
            <PageHeader
                title={t('budgets.title')}
                description={t('envelopes.description')}
                createLabel={t('envelopes.create')}
                onCreateClick={isReadOnly ? undefined : form.openCreate}
            />

            <div className="mx-auto w-full max-w-[800px]">
                <BudgetsTabs active="envelopes">
                    <EnvelopeList
                        list={list}
                        currencies={currencies}
                        isLoading={isLoading}
                        emptyTitle={t('envelopes.emptyTitle')}
                        emptyDescription={t('envelopes.emptyDescription')}
                        onEdit={form.openEdit}
                        onDelete={(id) => deleteEnvelope.mutate(id)}
                        onToggleClosed={(envelope) => setClosed.mutate({ id: envelope.id, closed: !envelope.closed })}
                        onReorder={isReadOnly ? undefined : (envelopes) => reorder.mutate(envelopes.map((envelope) => envelope.id))}
                        isReadOnly={isReadOnly}
                    />
                </BudgetsTabs>
            </div>

            <EnvelopeFormDialog
                envelope={form.entity}
                open={form.open}
                onOpenChange={form.setOpen}
                onSubmit={form.submit}
                isSubmitting={form.isSubmitting}
            />
        </Page>
    )
}
