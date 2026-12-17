import { useTranslation } from 'react-i18next'
import { EntityFormDialog } from '@/components/shared'
import type { EnvelopeFormData } from '@/schemas'
import type { Envelope } from '@/types'
import { EnvelopeForm } from './EnvelopeForm'

const FORM_ID = 'envelope-form'

interface EnvelopeFormDialogProps {
    envelope?: Envelope | null
    open: boolean
    onOpenChange: (open: boolean) => void
    onSubmit: (data: EnvelopeFormData) => void
    isSubmitting?: boolean
}

export function EnvelopeFormDialog({ envelope, open, onOpenChange, onSubmit, isSubmitting }: EnvelopeFormDialogProps) {
    const { t } = useTranslation('pages')

    return (
        <EntityFormDialog<Envelope, EnvelopeFormData, EnvelopeFormData>
            entity={envelope}
            open={open}
            onOpenChange={onOpenChange}
            onSubmit={onSubmit}
            isSubmitting={isSubmitting}
            formId={FORM_ID}
            title={envelope ? t('envelopes.editTitle') : t('envelopes.createTitle')}
            description={t('envelopes.description')}
            toFormValues={(item) => ({
                name: item.name,
                targets: item.targets.map((target) => ({ currency_id: target.currencyId, amount: target.amount })),
                sources: item.sources.map((source) => ({ account_id: source.accountId, cap: source.cap })),
            })}
        >
            {({ formKey, formProps }) => (
                <EnvelopeForm
                    key={formKey}
                    defaultValues={formProps.defaultValues}
                    onSubmit={onSubmit}
                    onValuesChange={formProps.onValuesChange}
                    isSubmitting={formProps.isSubmitting}
                    formId={formProps.formId}
                    hideSubmit
                />
            )}
        </EntityFormDialog>
    )
}
