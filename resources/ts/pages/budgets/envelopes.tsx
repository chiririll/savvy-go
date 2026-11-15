import { useState, type ReactNode } from 'react'
import { LayoutGrid, List, Workflow } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Page, PageHeader } from '@/components/shared'
import { BudgetsTabs } from '@/components/features/budgets'
import { EnvelopeFlow, EnvelopeFormDialog, EnvelopeList, EnvelopeTreemap, Segmented } from '@/components/features/envelopes'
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

type View = 'list' | 'flow' | 'treemap'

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
    const [view, setView] = useState<View>('list')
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
                    {list && list.envelopes.length > 0 && (
                        <div className="mb-4 flex justify-end">
                            <Segmented<View>
                                value={view}
                                onChange={setView}
                                ariaLabel={t('envelopes.views.label')}
                                options={[
                                    { value: 'list', label: <ViewLabel icon={<List className="size-3.5" />} text={t('envelopes.views.list')} /> },
                                    { value: 'flow', label: <ViewLabel icon={<Workflow className="size-3.5" />} text={t('envelopes.views.flow')} /> },
                                    { value: 'treemap', label: <ViewLabel icon={<LayoutGrid className="size-3.5" />} text={t('envelopes.views.treemap')} /> },
                                ]}
                            />
                        </div>
                    )}
                    {list && view === 'flow' && <EnvelopeFlow list={list} currencies={currencies} />}
                    {list && view === 'treemap' && <EnvelopeTreemap list={list} currencies={currencies} />}
                    {(view === 'list' || !list || list.envelopes.length === 0) && (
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
                    )}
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

function ViewLabel({ icon, text }: { icon: ReactNode; text: string }) {
    return (
        <span className="flex items-center gap-1.5">
            {icon}
            {text}
        </span>
    )
}
