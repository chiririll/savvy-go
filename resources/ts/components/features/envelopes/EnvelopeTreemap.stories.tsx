import type { Meta, StoryObj } from '@storybook/react-vite'
import { expect, userEvent, within } from 'storybook/test'

import { currencies } from '@/test/fixtures'
import { useCurrenciesStore } from '@/stores/currencies'

import { EnvelopeTreemap } from './EnvelopeTreemap'
import { envelope, eur, list, target } from './envelopes.fixtures'

const meta = {
    title: 'features/envelopes/EnvelopeTreemap',
    component: EnvelopeTreemap,
    parameters: { layout: 'padded' },
    beforeEach: () => useCurrenciesStore.getState().setAll(currencies),
    args: { list, currencies },
} satisfies Meta<typeof EnvelopeTreemap>

export default meta
type Story = StoryObj<typeof meta>

export const TwoCurrencies: Story = {
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement)
        const tiles = await canvas.findByRole('list', { name: /Targets of the open envelopes in EUR/ })
        // The short envelope says what it lacks; a complete one does not.
        await expect(within(tiles).getByTitle(/Laptop/)).toHaveAttribute('title', expect.stringContaining('Short by'))
        await expect(within(tiles).getByTitle(/Rent buffer/)).not.toHaveAttribute('title', expect.stringContaining('Short by'))
        await expect(canvas.getByRole('list', { name: /Source accounts in EUR/ })).toBeVisible()

        await userEvent.click(canvas.getByRole('button', { name: 'JPY' }))
        await expect(await canvas.findByRole('list', { name: /Targets of the open envelopes in JPY/ })).toBeVisible()
    },
}

export const NothingCovered: Story = {
    args: { list: { envelopes: [envelope(7, 'New bike', [target(eur.id, 800, [])])], accounts: [] } },
}

export const OnlyClosed: Story = {
    args: { list: { envelopes: [list.envelopes[5]], accounts: [] } },
    play: async ({ canvasElement }) => {
        await expect(within(canvasElement).getByText('No open envelopes to draw.')).toBeVisible()
    },
}
