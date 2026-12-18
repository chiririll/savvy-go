# Accounts and reconciliation

The Accounts page has three tabs:

- **Accounts**: the active accounts.
- **Inactive** (`/accounts/inactive`): the accounts switched off. They appear nowhere else.
- **Reconciliations** (`/accounts/reconciliations`): the reconciliation points, see below.

## Reconciling balances

A **reconciliation point** records what an account really held at the end of a day: "on 4 Sept the account had 5 586". Add one after reading a bank statement or counting cash. It works like the initial balance, but for a date.

**Balances.** The initial balance and every point are anchors. The balance on a day is the latest anchor on or before it, plus the transactions after the anchor's date. Transactions on the point's own day are already inside it. A balance chart can therefore jump at a point. For a [credit card](credit-cards.md), the balance, the used amount and the available amount follow the point too.

**Difference.** For each point Savvy computes the **expected** balance: the previous anchor plus the transactions in between. The difference is actual minus expected. When it is not zero, transactions in that interval are missing or wrong, and more points narrow down where. Nothing is created for you: add the missing transactions. One added later with a date before the point changes the expected balance, and so can close the gap, but not the balance after the point.

**Rules.**

- One point per account and date. Saving again replaces it.
- The date cannot be in the future.
- Debt and space accounts cannot be reconciled.
- A balance with more decimals than the currency has is refused, not rounded.
- Several accounts saved together are stored all or none, and can be undone as one unit.
- Deleting a point puts the balance back to what the previous anchor gives.

### In the app

**Reconcile** on the Accounts page (hidden from read-only members) opens a dialog:

1. Pick the **date**, today by default.
2. Every account has a row filled with its computed balance on that date. Type the real balance, or a [formula](transactions.md#the-transaction-form) such as `120+35.5`; the row shows the difference to the expected balance. **×** removes a row, **+ Add account** brings it back.
3. **Save** stores a point for every row left. It stays off while a formula does not work.

The **Reconciliations** tab lists the days that have points, newest first, with the number of accounts checked and the total difference in the base currency. Open a day to see each account: its difference in its own currency, `expected → actual` (one value when they match) and the note.

In the transaction list, a day with points has a **Reconciled** line with the day's total difference in the base currency (`Reconciled -49.5`). Its **?** button shows the details per account and lets you delete a point.

### API and MCP

See [Reconciliation points](api.md#reconciliation-points). The [MCP](mcp.md) tools are `reconcile_account`, `list_reconciliations` and `delete_reconciliation`.

## Envelopes

A bank, cash or crypto account can be a source of an [envelope](envelopes.md). Its row then shows the **unassigned** amount: the part of the balance no envelope has marked. A deactivated account gives nothing to envelopes.
