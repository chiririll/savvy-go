# Split payments

One purchase is often paid in several pieces: half cash and half card, or euros with the change handed back in dinars. It is still **one transaction**, with:

- a **payment** for each account that moved money. Balances follow the payments.
- one or more **lines** that say what the money was for. Budgets and reports follow the lines.

## Several accounts

In an **Expense** or **Income**, the **+** at the end of the **Amount / Account** labels adds a payment, **×** removes one.

- An account can be used once per transaction: each picker leaves out the accounts already taken, and **+** is off when none is left.
- Payments can be in different currencies. The **Amount** label shows a total per currency.
- Under every account the form shows its balance before and after. Saving a transaction that takes accounts below zero asks once, listing them.

## Change

Rent is 450 EUR. You hand over 500 EUR and get 5,900 RSD back.

- **Amount** is what you handed over: 500, from the account you paid with.
- **Change** (above the tags) takes a row for the money that came back: 5,900 and the dinar account. Add one row per account that got change.

The transaction has two payments, −500 EUR and +5,900 RSD, and one line of 450 EUR. No exchange rate is stored: reports convert each amount to the base currency at its own day's rates.

Change can be in any currency, and a line can be in the currency of a change account. Change cannot be worth as much as the payments or more, counted in the base currency at the current rates: the form says so and does not save. An income has no change section unless a saved one has some.

## Several categories

A new income or expense has one line that takes the whole payment. The **+** beside the category adds lines, so one payment can cover several categories (a shop with food and cleaning products). **×** removes a line; removing all of them returns to a single category.

- Each line has a category and an amount, plus a currency when the accounts use more than one.
- **Default category.** Once there are lines, the category field becomes the default category. Lines that cover less than the payments put the rest there, as one more line (without a category if none is set). While the lines cover everything, the field is locked.
- The form warns when the lines cover too little or too much, and still saves.

### Line notes

A line has a **note** in markdown, for example a list of what you bought:

```
- milk
- bread, 2 pcs
- [ ] return the bottle
```

The pencil opens a markdown editor with a preview (bold, italic, lists, task lists, links, code). A single line that leaves part of the payment to the default category has no note; the title says what it is. Notes show in the transaction's details, never in the list.

### Letting the amount follow the categories

Once there are lines, each payment amount has a **lock**.

- **Open** (the start): the amount is the sum of the lines in that account's currency, plus any change in it, and cannot be typed. Change a line and the payment follows. This is how to enter a receipt category by category and let the total come out.
- **Closed**: the payment is fixed, and the lines split it, with the rest going to the default category. Typing in the payment never changes the lines.

Click the lock to switch. It stays closed, and says why, when the payment has nothing clear to follow:

- **Several payments in the same currency**: it is unclear which one should take a line's change.
- **Change in another currency** than the payment (the rent example): turning it into the payment's currency would need a rate, and none is stored. Type what you handed over.
- **No line in the payment's currency.** A payment follows only lines in its own currency.

When the lines are removed while a payment follows them, it returns to the amount it had before. When it stops for another reason, it keeps the amount it has.

The lock is not saved. A transaction whose lines add up to its payment opens with the lock open; one whose lines cover less opens with it closed, so opening it changes nothing. Change rows have no lock.

## In the list

A transaction is one row, however many accounts paid.

- The amount is what the payments net to. Across several currencies it is the total converted to the first currency, marked with an asterisk, with the exact amounts in a tooltip.
- The subtitle says "N categories" when there are several lines.
- Filtering by account shows every transaction with a payment on it.

Click the row for the payments, lines and notes, see [Opening a transaction](transactions.md#opening-a-transaction).

## Rules

- A payment of zero is refused.
- A transaction dated in the future, or without a date, is pending and moves no balance.
- Payments and lines are saved together or not at all.
- Automation rules run once on the transaction.
- Editing opens all payments, change and lines in the same form. Transfers, debt payments and one side of a transfer to another space have their own limits, see [The transaction form](transactions.md#the-transaction-form).

## Upgrading from v1.0

The first start on v1.1 converts what was saved:

- **Parts of a v1.0 split payment** stay separate transactions with one payment each. They are not merged; make a new split payment if you want one transaction.
- **Items** of a transaction become a markdown list in the note of its line (`- name`). Quantities and prices are dropped.

## API and MCP

A transaction carries `payments` and `lines`, see [Transactions](api.md#transactions). The old `/transaction-groups` endpoints and the `*_transaction_group` tools are gone.
