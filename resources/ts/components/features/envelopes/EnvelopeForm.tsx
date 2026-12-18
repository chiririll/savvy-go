import { useTranslation } from 'react-i18next'
import { useFieldArray, useForm } from 'react-hook-form'
import { ArrowDown, ArrowUp, Plus, Trash2 } from 'lucide-react'
import { schemaResolver } from '@/lib/ui/form-resolver'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Form, FormControl, FormField, FormItem, FormMessage } from '@/components/ui/form'
import { envelopeSchema, type EnvelopeFormData } from '@/schemas'
import { useAccounts, useFormValuesChange } from '@/hooks'
import {
    AccountSelect,
    CurrencyIdField,
    FormInputField,
    FormSubmitButton,
    FormWrapper,
} from '@/components/shared'
import { ENVELOPE_SOURCE_TYPES, type EnvelopeSourceType } from '@/types'

interface EnvelopeFormProps {
    defaultValues?: Partial<EnvelopeFormData>
    onSubmit: (data: EnvelopeFormData) => void
    onValuesChange?: (data: EnvelopeFormData) => void
    isSubmitting?: boolean
    submitLabel?: string
    formId?: string
    hideSubmit?: boolean
}

const isSourceType = (type: string): type is EnvelopeSourceType =>
    (ENVELOPE_SOURCE_TYPES as readonly string[]).includes(type)

export function EnvelopeForm({
    defaultValues,
    onSubmit,
    onValuesChange,
    isSubmitting,
    submitLabel,
    formId,
    hideSubmit,
}: EnvelopeFormProps) {
    const { t } = useTranslation(['common', 'forms'])
    const { data: accounts } = useAccounts({ exclude_debts: true })

    const form = useForm<EnvelopeFormData>({
        resolver: schemaResolver<EnvelopeFormData>(envelopeSchema),
        defaultValues: {
            name: '',
            targets: [{ currency_id: 0, amount: 0 }],
            sources: [],
            ...defaultValues,
        },
    })
    const targets = useFieldArray({ control: form.control, name: 'targets' })
    const sources = useFieldArray({ control: form.control, name: 'sources' })

    useFormValuesChange(form, onValuesChange)

    const targetCurrencies = new Set(form.watch('targets').map((target) => Number(target.currency_id)))
    const usedAccounts = form.watch('sources').map((source) => Number(source.account_id))
    // Only bank, cash and crypto accounts in the currencies of the targets can fill them, once per envelope.
    const unavailable = (accounts ?? [])
        .filter((account) => !isSourceType(account.type) || !targetCurrencies.has(account.currency?.id ?? -1))
        .map((account) => account.id)

    return (
        <FormWrapper>
            <Form {...form}>
                <form id={formId} onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
                    <FormInputField
                        control={form.control}
                        name="name"
                        label={t('fields.name')}
                        inputProps={{ placeholder: t('forms:envelopes.namePlaceholder') }}
                    />

                    <fieldset className="space-y-2">
                        <legend className="text-sm font-medium">{t('forms:envelopes.targets')}</legend>
                        <p className="text-xs text-muted-foreground">{t('forms:envelopes.targetsHelp')}</p>
                        {targets.fields.map((item, index) => (
                            <div key={item.id} className="grid grid-cols-[1fr_1fr_auto] items-start gap-2">
                                <FormField
                                    control={form.control}
                                    name={`targets.${index}.amount`}
                                    render={({ field }) => (
                                        <FormItem className="min-w-0">
                                            <FormControl>
                                                <Input
                                                    {...field}
                                                    type="number"
                                                    step="any"
                                                    min="0"
                                                    aria-label={t('forms:envelopes.targetAmount')}
                                                    placeholder="1000"
                                                />
                                            </FormControl>
                                            <FormMessage />
                                        </FormItem>
                                    )}
                                />
                                <FormField
                                    control={form.control}
                                    name={`targets.${index}.currency_id`}
                                    render={({ field }) => (
                                        <FormItem className="min-w-0">
                                            <CurrencyIdField value={field.value} onChange={field.onChange} />
                                            <FormMessage />
                                        </FormItem>
                                    )}
                                />
                                <Button
                                    type="button"
                                    variant="ghost"
                                    size="icon"
                                    disabled={targets.fields.length === 1}
                                    aria-label={t('forms:envelopes.removeTarget')}
                                    onClick={() => targets.remove(index)}
                                >
                                    <Trash2 className="size-4" />
                                </Button>
                            </div>
                        ))}
                        <FieldArrayError message={form.formState.errors.targets?.root?.message ?? form.formState.errors.targets?.message} />
                        <Button type="button" variant="outline" size="sm" onClick={() => targets.append({ currency_id: 0, amount: 0 })}>
                            <Plus className="size-4" />
                            {t('forms:envelopes.addTarget')}
                        </Button>
                    </fieldset>

                    <fieldset className="space-y-2">
                        <legend className="text-sm font-medium">{t('forms:envelopes.sources')}</legend>
                        <p className="text-xs text-muted-foreground">{t('forms:envelopes.sourcesHelp')}</p>
                        {sources.fields.map((item, index) => (
                            <div key={item.id} className="grid grid-cols-[1fr_7rem_auto] items-start gap-2">
                                <FormField
                                    control={form.control}
                                    name={`sources.${index}.account_id`}
                                    render={({ field }) => (
                                        <FormItem className="min-w-0">
                                            <AccountSelect
                                                value={field.value}
                                                onChange={field.onChange}
                                                activeOnly={false}
                                                showBalance
                                                excludeIds={[
                                                    ...unavailable,
                                                    ...usedAccounts.filter((id) => id !== Number(field.value)),
                                                ]}
                                            />
                                            <FormMessage />
                                        </FormItem>
                                    )}
                                />
                                <FormField
                                    control={form.control}
                                    name={`sources.${index}.cap`}
                                    render={({ field }) => (
                                        <FormItem className="min-w-0">
                                            <FormControl>
                                                <Input
                                                    {...field}
                                                    value={field.value ?? ''}
                                                    type="number"
                                                    step="any"
                                                    min="0"
                                                    aria-label={t('forms:envelopes.cap')}
                                                    placeholder={t('forms:envelopes.capPlaceholder')}
                                                />
                                            </FormControl>
                                            <FormMessage />
                                        </FormItem>
                                    )}
                                />
                                <div className="flex">
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="icon"
                                        disabled={index === 0}
                                        aria-label={t('forms:envelopes.moveUp')}
                                        onClick={() => sources.move(index, index - 1)}
                                    >
                                        <ArrowUp className="size-4" />
                                    </Button>
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="icon"
                                        disabled={index === sources.fields.length - 1}
                                        aria-label={t('forms:envelopes.moveDown')}
                                        onClick={() => sources.move(index, index + 1)}
                                    >
                                        <ArrowDown className="size-4" />
                                    </Button>
                                    <Button
                                        type="button"
                                        variant="ghost"
                                        size="icon"
                                        aria-label={t('forms:envelopes.removeSource')}
                                        onClick={() => sources.remove(index)}
                                    >
                                        <Trash2 className="size-4" />
                                    </Button>
                                </div>
                            </div>
                        ))}
                        <FieldArrayError message={form.formState.errors.sources?.root?.message ?? form.formState.errors.sources?.message} />
                        <Button type="button" variant="outline" size="sm" onClick={() => sources.append({ account_id: 0, cap: null })}>
                            <Plus className="size-4" />
                            {t('forms:envelopes.addSource')}
                        </Button>
                    </fieldset>

                    <FormSubmitButton hidden={hideSubmit} isSubmitting={isSubmitting} label={submitLabel} />
                </form>
            </Form>
        </FormWrapper>
    )
}

function FieldArrayError({ message }: { message?: string }) {
    return message ? <p className="text-sm text-destructive" role="alert">{message}</p> : null
}

