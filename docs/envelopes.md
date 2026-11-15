# Envelopes

An **envelope** marks money that sits in your accounts for a purpose: "1 000 EUR and 40 000 RSD are for the vacation". It names the accounts the money may come from. Savvy then shows how much of each envelope your accounts cover today, and how much money in each account is still unmarked.

Nothing is moved. An envelope creates no transaction and changes no balance; it is a way of looking at the balances you already have.

Envelopes live on the **Envelopes** tab of the **Budgets** page. They are not spending budgets: a budget limits what you spend in a period, an envelope sets money aside.

## How an envelope is built

- **Name** and **priority**. The list is in priority order; the first envelope is filled first.
- **Targets**: an exact amount in one currency. An envelope has at most one target per currency, so a goal that needs several currencies has one target for each ("1 000 EUR" and "40 000 RSD").
- **Sources**: the accounts the envelope may take from, in the order they are tried. A source can have a **cap**, in the account's currency: "at most 300 from Cash".
- **Closed**: switched off by hand, for a goal that was reached and spent or dropped. A closed envelope takes nothing and is never complete. **Reopen** brings it back.

## There is no conversion

A target is filled only from accounts in **its own currency**. Rates are never read: 1 000 EUR in an envelope is never covered by dollars. This keeps every amount exact and the result independent of the rates.

## How the fill is worked out

The fill is **computed, not stored**. Each time the page is read, Savvy works it out from the current balances, like a balance itself. Each currency is handled on its own, in whole minor units, with no rounding.

1. Every source account starts with its current balance as free money; a negative balance counts as 0. An inactive account gives nothing.
2. Open envelopes are taken in priority order.
3. For each target, the envelope's sources in that currency are tried in their order. From each, Savvy takes the smallest of: the account's free money, the source's cap and what the target still needs.
4. What is still free in an account is its **unassigned** money; what envelopes took is **assigned**.

Example: Card 1 000 EUR, Savings 800 EUR, Cash 60 000 RSD.

| # | Envelope | Targets | Sources in order | Takes | Result |
|---|----------|---------|------------------|-------|--------|
| 1 | Rent buffer | 600 EUR | Card | 600 from Card | complete |
| 2 | Vacation | 1 000 EUR, 40 000 RSD | Savings, Card, Cash | 800 from Savings, 200 from Card, 40 000 from Cash | complete |
| 3 | Laptop | 900 EUR | Card, Savings | 200 from Card | 200 of 900, not complete |

Unassigned: 20 000 RSD in Cash.

Things that follow from this:

- For every account, assigned plus unassigned is its balance. Envelopes can never hold more than the accounts do.
- The result follows the balances. An expense, a [reconciliation point](accounts.md#reconciling-balances) or a changed initial balance can make a complete envelope incomplete again; nothing has to be repaired by hand.
- The fill is greedy. A higher envelope may take from an account a lower one needed, even if the higher one had another source. The order of sources is how you steer this. The details of an envelope show who took what ("Vacation took 200 from Card").
- There is no total for an envelope with several currencies, because that would need a rate. Progress is shown per target, and the envelope as "1 of 2 complete".

## In the app

- **Three views**, picked with the switch above the envelopes: **List**, **Flow** and **Treemap**. Flow and Treemap draw one currency at a time, since nothing is converted; with targets in several currencies a switch picks the currency. Above both are the totals in that currency: in envelopes and not covered.
- **List** shows each envelope in its chart color with one full-width bar. Each currency gets an equal share of it. The bar shows first what every target has, then what every target still needs, for example `[ EUR 500 | USD 300 | 900 to go | 200 to go ]`; hover a part for its currency. The state is complete, not complete or closed. Drag a row to change the priority. Above the list, a note shows the money in the source accounts that no envelope took, per currency.
- **Flow** is a flow chart. The source accounts are on the left and the open envelopes on the right, in priority order. Each band is what one envelope took from one account, so you see which envelope used an account first. An envelope is as tall as its target: the part no band reaches is drawn empty, with a dashed outline, and is what the target still needs. Hover a band or a node for its amount. Click an envelope to zoom in (the chart grows from where you clicked): only its bands and the accounts that gave to it stay, each sized by what it gave. Click it again or **All envelopes** to go back.
- **Treemap** draws each open envelope as a tile whose size is its target. Tiles keep the priority order and read like text: the first envelope is top-left, then left to right and row by row. Each tile shows its priority number. The solid part is what the accounts cover, the striped part is what is still missing. Below it, one column per source account on one scale shows how much each envelope took from the account; the colors match the tiles. Hover a tile or a segment for its amount.
- **Opening a row** shows where the money comes from: per source the amount taken and the cap, and, for a target that is short, how much it is short by and which higher envelopes took from its sources. A source that is inactive is marked; a target with no source left says so.
- **New envelope** asks for the name, the targets (amount and currency) and the sources (account, optional cap, order). The account list offers only accounts in the currencies of the targets.
- **Close** / **Reopen** switch an envelope off and on. **Delete** removes the envelope; the money stays where it is.
- On the **Accounts** page, an account that is a source of an envelope shows the **unassigned** amount under its balance.

Read-only members see the tab but cannot change it.

## Rules

Checked when an envelope is saved; a refused save changes nothing.

- The name is not empty. There is at least one target.
- Each target amount is positive and has no more decimals than its currency. It is refused, not rounded.
- Every target has at least one source in its currency, and every source's currency has a target.
- A source is a bank, cash or crypto account. Credit cards, debts and space accounts are refused. An account appears once per envelope.
- A cap is positive and in the account's currency.

Envelopes never block anything else:

- A **deactivated** account stays a source and gives nothing.
- A **deleted** account disappears from the sources. A target left with no source stays, unfilled.
- Deleting a currency is refused while an envelope has a target in it.

Envelopes are not in **Recent actions**, the same as budgets.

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

An assistant connected over [MCP](mcp.md) has `list_envelopes`, `create_envelope`, `update_envelope`, `reorder_envelopes` and `delete_envelope`.

## Demo data

The seeded **Demo** space has four envelopes, see [Development](development.md#demo-data): an emergency fund, a trip in two currencies, a laptop that is always short because its sources are capped, and closed winter tires.
