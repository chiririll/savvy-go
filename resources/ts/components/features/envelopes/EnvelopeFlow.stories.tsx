import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, waitFor, within } from 'storybook/test'

import { currencies } from '@/test/fixtures'
import { useCurrenciesStore } from '@/stores/currencies'

import { EnvelopeFlow } from './EnvelopeFlow'
import { envelope, eur, list, target } from './envelopes.fixtures'

const meta = {
    title: 'features/envelopes/EnvelopeFlow',
    component: EnvelopeFlow,
    parameters: { layout: 'padded' },
    beforeEach: () => useCurrenciesStore.getState().setAll(currencies),
    args: { list, currencies },
} satisfies Meta<typeof EnvelopeFlow>

export default meta
type Story = StoryObj<typeof meta>

const chartText = (root: HTMLElement) => root.querySelector('[_echarts_instance_]')?.textContent ?? ''

export const TwoCurrencies: Story = {
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement)
        await expect(canvas.getByText('Not covered')).toBeVisible()
        await waitFor(() => expect(chartText(canvasElement)).toContain('Laptop'))
        // The closed envelope's currency has no chart of its own.
        await expect(canvas.queryByRole('button', { name: 'USD' })).toBeNull()

        await userEvent.click(canvas.getByRole('button', { name: 'JPY' }))
        await waitFor(() => expect(chartText(canvasElement)).toContain('Cash'))
        await expect(chartText(canvasElement)).not.toContain('Laptop')
    },
}

export const OneCurrency: Story = {
    args: { list: { envelopes: list.envelopes.slice(0, 2), accounts: list.accounts.slice(0, 2) } },
    play: async ({ canvasElement }) => {
        await expect(within(canvasElement).queryByRole('group', { name: 'Currency' })).toBeNull()
    },
}

export const NothingCovered: Story = {
    args: { list: { envelopes: [envelope(7, 'New bike', [target(eur.id, 800, [])])], accounts: [] } },
}

export const OnlyClosed: Story = {
    args: { list: { envelopes: [list.envelopes[5]], accounts: [] } },
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement)
        await expect(canvas.getByText('No open envelopes to draw.')).toBeVisible()
        await expect(canvas.queryByRole('region', { name: 'Where the money is' })).toBeNull()
    },
}
