# Envelopes

An **envelope** marks money in your accounts for a purpose: "1 000 EUR and 40 000 RSD are for the vacation". Savvy shows how much of each envelope your accounts cover today, and how much money in each account is still unmarked.

Nothing is moved. An envelope creates no transaction and changes no balance. It is also not a budget: a budget limits what you spend in a period, an envelope sets money aside.

Open **Envelopes** from the sidebar, next to **Budgets**. Bookmarks to `/budgets/envelopes` redirect to `/envelopes`.

## Parts of an envelope

- **Name** and **priority**. The first envelope in the list is filled first.
- **Targets**: an exact amount, at most one per currency ("1 000 EUR" and "40 000 RSD").
- **Sources**: the accounts it may take from, in the order they are tried. A source can have a **cap** in the account's currency: "at most 300 from Cash".
- **Closed**: switched off by hand, for a goal that was reached or dropped. A closed envelope takes nothing and is never complete. **Reopen** brings it back.

A target is filled only from accounts in **its own currency**. Rates are never read, so every amount is exact.

## How the fill is worked out

The fill is computed from the current balances each time the page is read. It is never stored. Each currency is handled on its own, in whole minor units.

1. Every source account starts with its balance as free money. A negative balance counts as 0, an inactive account gives nothing.
2. Open envelopes are taken in priority order.
3. For each target, the sources in its currency are tried in order. Each gives the smallest of: its free money, its cap, and what the target still needs.
4. What is left free in an account is **unassigned**; what envelopes took is **assigned**.

Example: Card 1 000 EUR, Savings 800 EUR, Cash 60 000 RSD.

| # | Envelope | Targets | Sources in order | Takes | Result |
|---|----------|---------|------------------|-------|--------|
| 1 | Rent buffer | 600 EUR | Card | 600 from Card | complete |
| 2 | Vacation | 1 000 EUR, 40 000 RSD | Savings, Card, Cash | 800 from Savings, 200 from Card, 40 000 from Cash | complete |
| 3 | Laptop | 900 EUR | Card, Savings | 200 from Card | 200 of 900, not complete |

Unassigned: 20 000 RSD in Cash.

What follows from this:

- Assigned plus unassigned is always the account's balance. Envelopes never hold more than the accounts do.
- The fill follows the balances. An expense, a [reconciliation point](accounts.md#reconciling-balances) or a changed initial balance can make a complete envelope incomplete again. Nothing needs repairing by hand.
- The fill is greedy: a higher envelope may take from an account a lower one needed, even if it had another source. Steer this with the order of sources.
- An envelope with several currencies has no total, since that would need a rate. Progress is per target, and the envelope shows "1 of 2 complete".

## In the app

The switch above the envelopes picks one of three views. Flow and Treemap draw one currency at a time, with a currency switch and the totals (in envelopes, not covered) above them.

- **List**: one bar per envelope, split equally between its currencies. It shows what each target has, then what each still needs: `[ EUR 500 | USD 300 | 900 to go | 200 to go ]`. Drag a row to change the priority. A note above the list shows the money in source accounts that no envelope took.
- **Flow**: source accounts on the left, open envelopes on the right in priority order. Each band is what one envelope took from one account. An envelope is as tall as its target; the dashed, empty part is what it still needs. Click an envelope to see only its own bands; click again or **All envelopes** to go back.
- **Treemap**: one tile per open envelope, sized by its target, in priority order from the top left. The solid part is covered, the striped part is missing. Below, one column per source account shows how much each envelope took from it.

Hover any part of a view for its amount.

Other things:

- **Opening a row** shows, per source, the amount taken and the cap. For a short target it shows how much is missing and which higher envelopes took from its sources ("Vacation took 200 from Card").
- **New envelope** asks for the name, the targets and the sources. Only accounts in the targets' currencies are offered.
- **Close** and **Reopen** switch an envelope off and on. **Delete** removes it; the money stays where it is.
- On the **Accounts** page, a source account shows its **unassigned** amount under the balance.

Read-only members see the tab but cannot change it. Envelopes are not in **Recent actions**, the same as budgets.

## Rules

Checked on save. A refused save changes nothing.

- The name is not empty, and there is at least one target.
- A target amount is positive and has no more decimals than its currency. It is refused, not rounded.
- Every target has a source in its currency, and every source's currency has a target.
- A source is a bank, cash or crypto account (no credit cards, debts or space accounts), once per envelope.
- A cap is positive.

Envelopes never block anything else:

- A **deactivated** account stays a source and gives nothing.
- A **deleted** account disappears from the sources. A target left with no source stays, unfilled.
- Only deleting a currency is refused, while an envelope has a target in it.

## API and MCP

Envelopes use the **Budgets** permission: `budgets:read` to list, `budgets:write` to add, change or reorder, `budgets:delete` to delete. See [Access](api.md#access).

| Method and path | Does |
|-----------------|------|
| `GET /api/spaces/{id}/envelopes` | envelopes in priority order with the fill of every target, plus the source accounts with `balance`, `assigned` and `unassigned` |
| `POST /api/spaces/{id}/envelopes` | add an envelope; it gets the lowest priority |
| `GET`, `PUT`, `PATCH`, `DELETE /api/spaces/{id}/envelopes/{envelope}` | one envelope; targets and sources replace the stored ones when sent; `closed` closes or reopens |
| `POST /api/spaces/{id}/envelopes/reorder` | `{"ids": [3, 1, 2]}`, highest priority first |

```bash
curl -X POST https://your-savvy.example/api/spaces/1/envelopes \
  -H "Authorization: Bearer svy_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{"name": "Vacation",
       "targets": [{"currency_id": 1, "amount": 1000}, {"currency_id": 3, "amount": 40000}],
       "sources": [{"account_id": 5}, {"account_id": 2, "cap": 300}, {"account_id": 7}]}'
```

The [MCP](mcp.md) tools are `list_envelopes`, `create_envelope`, `update_envelope`, `reorder_envelopes` and `delete_envelope`.

The seeded Demo space has four envelopes, see [Demo data](development.md#demo-data).
