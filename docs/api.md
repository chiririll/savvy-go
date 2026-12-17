# API

Connect scripts and external apps with an API token.

1. Open **Account → API tokens** and create a token: a name, the spaces it may reach, what it may do there and an optional expiration. The token is shown once.
2. Send it as a bearer token.

Finances belong to a space, so their endpoints are under `/api/spaces/{id}/…`. List your spaces to find the id (each has a `name`, and an `emoji` and a `color` that are `null` when not set):

```bash
curl -H "Authorization: Bearer svy_xxxxxxxx" https://your-savvy.example/api/spaces

curl -H "Authorization: Bearer svy_xxxxxxxx" https://your-savvy.example/api/spaces/1/accounts

curl -X POST https://your-savvy.example/api/spaces/1/tags \
  -H "Authorization: Bearer svy_xxxxxxxx" \
  -H "Content-Type: application/json" \
  -d '{"name": "from-script"}'
```

**Confirming with your password.** Creating a token or giving one more access asks for your password again (an authenticator or recovery code with 2FA). So does allowing an AI app to connect, adding or removing a passkey and turning on 2FA. Someone who gets hold of a signed-in browser then cannot add a way in that outlives it. Accounts that sign in only through single sign-on are not asked. Wrong answers count against the sign-in rate limit.

## Access

A token acts as its owner, but only as far as you let it. Give each token the least it needs.

**Spaces.** A token reaches the spaces you choose, or all your spaces, including ones you join later. Any other space answers `404`, like one that does not exist, and `GET /api/spaces` lists only the spaces it reaches. A token loses a chosen space when it is deleted; with no spaces left it reaches nothing.

**Presets.**

| Preset | The token can |
|--------|---------------|
| Viewer | read everything in its spaces |
| Editor | read everything; edit transactions, accounts, budgets, debts, recurring payments, tags and automation (not categories, currencies, reports, transfers or the space). Tick **Allow deleting transactions** to let it delete them too |
| Admin | read, change and delete everything in its spaces |
| Custom | choose a level for each part below |

**Permissions.** Each part of a space is granted as `read`, `write` (add and change) or `delete`. Each level includes the ones before it. A request outside the grants answers `403`.

| Part | Covers |
|------|--------|
| Accounts | accounts, their balance history and reconciliation points |
| Transactions | transactions, summaries, imports and uploads |
| Categories, Tags | categories and tags |
| Currencies | the space's currencies and rates |
| Budgets, Debts, Recurring, Automation | budgets and [envelopes](envelopes.md), debts, recurring transactions, automation rules and their logs |
| Reports | all reports. They aggregate your transactions, so a reports grant shows their totals even without a transactions grant |
| Space | the space itself, its members, settings and links |
| Transfers | transfers with linked spaces |

From a script, the body is `{"name": "Budget bot", "preset": "editor", "space_ids": [1]}` or, with a custom set, `{"name": "Budget bot", "permissions": ["transactions:read", "budgets:read"], "space_ids": [1]}`.

**Limits.**

- **A token is never more powerful than you.** Your role in each space is checked on every request. An Admin token in a space where you are a viewer cannot write, and when you are demoted or removed your tokens lose that access at once.
- **No token can** manage users, identity providers, passwords, 2FA, passkeys, API tokens, settings, backups, invitations or space administration.
- **Synced spaces.** Changing categories or tags of a space in a [sync group](spaces.md#shared-categories-and-tags) needs a token that reaches every space of the group, and you must be allowed to edit each of them. Otherwise the request answers `403` and changes nothing. The token form warns you and names the spaces the token would not reach. Tokens cannot create or change sync groups.

**Changing a token.** The pencil next to a token changes its spaces and permissions. The app keeps its secret, and the change applies from its next request. Revoking a token cuts the app off at once.

## Reconciliation points

A [reconciliation point](accounts.md#reconciling-balances) pins an account's balance to the real one at the end of a date. Points use the accounts permission: `accounts:read` to list, `accounts:write` to add, `accounts:delete` to delete. Amounts are JSON numbers in the account's currency.

```bash
curl -X POST https://your-savvy.example/api/spaces/1/reconciliations \
  -H "Authorization: Bearer svy_xxxxxxxx" -H "Content-Type: application/json" \
  -d '{"date": "2026-11-01", "items": [{"accountId": 1, "actualBalance": 950.5, "note": "counted"}]}'
```

It answers `201` with the points in the order sent:

```json
{"data": [{"id": 5, "accountId": 1, "date": "2026-11-01", "actualBalance": 950.5, "expectedBalance": 1000,
           "difference": -49.5, "note": "counted", "differenceBase": -49.5}]}
```

- `differenceBase` is in the base currency, `null` when the currency has no rate.
- All items are stored or none. The same account and date again replaces the point.
- `422`: an empty list, a bad or future date, an account twice, an unknown, debt or space account, or a balance with more decimals than the currency.

| Route | Does |
|-------|------|
| `GET /reconciliations?account_ids=1,2&start_date=&end_date=` | points, newest first |
| `GET /accounts/{id}/reconciliations` | one account's points |
| `DELETE /reconciliations/{id}` | remove a point (`204`) |
| `GET /reconciliations-days?start_date=&end_date=` | points grouped by day, newest first: `[{"date": "2026-11-01", "differenceBase": -49.5, "unconverted": false, "points": [...]}]`. `unconverted` is true when a point without a rate is left out of the sum |

## Transactions

A transaction is one event with the **payments** that moved the money and the **lines** that say what it was for.

```json
{
  "type": "expense",
  "date": "2026-11-02",
  "description": "Souvenirs",
  "payments": [
    {"account_id": 1, "amount": "-50.00"},
    {"account_id": 4, "amount": "11.50"}
  ],
  "lines": [
    {"category_id": 7, "currency_id": 2, "amount": "40.00", "note": "magnets"}
  ],
  "tag_ids": [3]
}
```

- **Payment**: money that moved on one account, signed, in that account's currency. An expense is negative, an income positive, and change is a payment of the opposite sign on another account. An account appears once. Zero is refused.
- **Line**: a positive amount for a category of the transaction's type, in one of the currencies of the payment accounts (`currency_id` can be left out when they share one). An income or expense needs at least one line; a transfer may have fee lines in expense categories. Reports read income and expense amounts from lines, so change is never income.
- **Note**: a line's `note` is markdown with no length limit of its own. A list of products is a markdown list.
- **Payments and lines need not agree.** On save, the API converts both to the base currency at the current rates and answers `difference` (payments less lines) if they disagree. It never refuses the save for that.
- **Debt and space accounts** cannot be paid directly: a debt moves through the debts endpoints, a space account through a transfer to another space.
- **Unknown keys are refused**, so the flat shape of earlier versions (`account_id`, `amount`, `items`) gets a `422`.

An answer carries `payments`, `lines`, `amount` (what the payments net to, `null` across several currencies), `actions` (`edit`, `editDetails`, `delete`, `duplicate`, `confirm`, `skip`) and `restrictions`, the reasons it cannot be changed freely:

| Reason | Meaning | Allowed |
|---|---|---|
| `debt` | a payment on a debt account | details only (description, tags, notes) |
| `space_transfer` | one side of a transfer between spaces | everything except its space payment, the paired payment and the date |
| `transfer_review` | that transfer is in review | nothing |
| `recurring_pending` | the open occurrence of a recurring rule | confirm or skip |

**Bulk.** Both take `{"transactions": [...]}` with up to 500 items, store all or none, fail with the position of a bad item (`transaction 3: …`) and answer with the transactions in the order sent.

- `POST /transactions/bulk`: each item is a `POST /transactions` body.
- `PATCH /transactions/bulk`: each item is an `id` plus the fields to change. An unknown id answers `404`, an id listed twice is refused. The audit entries of one call share a `batch_id`, so one rollback undoes it all.

**Confirm.** `POST /transactions/{id}/confirm` takes an optional `date`. For the open occurrence of a recurring rule it may also take `payments` and `lines` with the real amounts. Confirming or skipping an occurrence makes the rule's next one.

### External id and duplicates

Send `external_id` (up to 255 characters) with a new transaction to give it your own key, such as the receipt number `F6HDVMNQ-5105`. It can be set only on creation.

Savvy records where the request came from as `externalSource`: `ui`, `api` (a personal token), `mcp` (an AI assistant) or `csv` (the import). You cannot set it.

- **Same source, same id: `409`.** A retry after a timeout stores nothing and answers `{"error": "external_id_exists", "external_id": "…", "transaction_id": 42}`. In a bulk request one repeated key stops the whole request, also when it repeats inside the request.
- **Same id, another source: stored, with a warning.** The answer lists such transactions in `externalMatches` (`[{"source": "api", "transactionId": 42}]`). It may be one event entered twice or two events sharing a number; look before you delete one.
- **"Was this receipt entered?"** `GET /transactions?external_id=F6HDVMNQ-5105` finds it under any source; `external_source` narrows it to one.

**Without a key.** `POST /transactions/find-similar` helps with a source such as a bank statement. It takes `{"items": [...], "date_tolerance_days": 1, "max_per_item": 5}` with up to 500 items, each `{"key", "date", "amount", "currency" or "account_id", "description", "external_id"}`. The answer has one entry per item, in order, with `matches`: entered transactions that look like it, best first, each with its `reasons` (`external_id`, `amount`, `date`, `account`, `description`).

- The amount must equal a payment exactly in the item's currency, ignoring the sign, so 10 USD never matches 10 JPY. An amount with more decimals than the currency keeps matches nothing.
- The date may differ by `date_tolerance_days` (0 to 31).
- Skipped transactions never match.
- A match is a hint, not proof.
- It stores nothing, but it is a POST, so it needs write permission.

### Recurring rules

A rule is `{"template": {...}, "schedule": {...}, "is_active": true}`.

- **Template**: a transaction as above. The amount of **one** payment may be `null` (with `"estimated": true`): each occurrence then takes whatever balances the others at that day's rates, which covers a transfer between currencies.
- **Schedule**: `{"frequency": "monthly", "interval": 1, "day_of_month": 5, "start": "2026-12-05", "end": null}`.
- A rule whose template stops working (an account was deleted) stops, with the reason in `error`. Saving it again clears the error.

## Money flow report

`GET /api/spaces/{space}/reports/money-flow` returns a graph in the space's base currency with node kinds `income`, `account`, `expense`, `kept` (inflow left in an account), `fromBalance` (outflow beyond inflow) and `transfer-space` (reserved for cross-space transfers). Each node has a unique `name` used by links and an `entityId` for its account or category, or `null` for nodes without one.

Income and spending links attribute lines to accounts in proportion to their payments within the same transaction, in base currency; these links are not a budget or a trace from a particular income to an expense.

`hasActivity` is a required boolean that reports whether the selected period and filters matched any eligible income, expense or transfer activity before simplifying the graph. It can be `true` even when opposite transfers cancel out and `links` is empty.

Opposite transfers are netted. To break a cycle, the smallest transfer link in that cycle is removed and reflected in the accounts' `kept` and `fromBalance` calculations instead. `totals.transferred` sums only the displayed transfer links, not gross transfer volume. `totals.savings` is income minus expenses and can be negative.

## Expense pace report

`GET /api/spaces/{space}/reports/expense-pace` returns cumulative daily spending by month. With `compare_with=previous_period`, each month includes `previousMonthDailyExpenses`, the cumulative daily spending for its full preceding calendar month under the same account, category, and tag filters. The field is `null` otherwise.

The chart shows the latest month in the page's selected date range. To inspect an earlier month, select it in the page's period control. **Previous period** adds a dotted **Previous month** line, aligned by day of month; only days present in both months are shown in the comparison. In the current month, the **Today** dot marks spending through `currentDay` (numbered from 1).

## Audit log

Every change to a transaction (created, edited, deleted, confirmed, skipped, or part of a bulk create) is written to the space's audit log in the same save as the change. An entry holds:

- when and who: the user, and the API token if there was one;
- the source: `ui`, `api`, `mcp`, or `system` for recurring rules and the like, with no user;
- the transaction before and after, with exact amounts in minor units.

A CSV import is one entry (`entity_type` `import`, no entity id) with how many transactions it created, skipped and rejected. It cannot be rolled back; find its transactions by the external source `csv`. Not logged yet: accounts, categories and the other parts of a space, and reordering transactions within a day.

| Route | Needs | Does |
|-------|-------|------|
| `GET /spaces/{id}/audit-log` | `audit:read` | newest first; filters `entity_type`, `entity_id`, `op`, `source`, `before` (the next page), `limit` (up to 200). A token sees the entries it made, a space admin all (and may filter with `token_id`), any other member their own. Each entry has `rollbackable` and, if not, `rollbackBlockedReason` |
| `GET /spaces/{id}/audit-log/{entry}` | `audit:read` | one entry with `before` and `after` |
| `POST /spaces/{id}/audit-log/rollback` | `audit:write` | undo `{"ids": [..]}` or a bulk call `{"batch_id": ".."}`, newest first, all or none. A token undoes only its own entries; in the app a space admin undoes any |
| `DELETE /spaces/{id}/audit-log` | space admin, signed in | clear the log (`?token_id=` only that token's entries) |

The `audit` permission is separate from the others: an Editor token has `audit:write`, a token made before it existed does not.

**Rollback** puts the saved copy back. It does not repeat the change through the normal rules, so a token that may add but not delete can still take its own create back. It answers `409` when:

- the transaction was changed after the entry (`changed_since`),
- the entry was already rolled back (`already_rolled_back`),
- a restored `external_id` is taken again (`external_id_exists`).

**Clearing** is manual; nothing prunes the log by itself. Afterwards the log holds one entry saying who cleared it, when, and how many entries went. Cleared entries can no longer be rolled back. Entries stay after the transaction, token or user they name is deleted.

The app shows the log under [Recent actions](spaces.md#recent-actions).

`GET /users` and `GET /spaces/{id}/members` carry `lastActiveAt`: when a session or API token of the user was last used, `null` if never.

## Updates

`PATCH` changes only the fields it sends. An explicit `null` clears an optional field such as a description or an end date. On a transaction, `payments` and `lines` are replaced as a whole when sent.

## Reference

Interactive reference (Swagger UI): `/api/docs`. Raw OpenAPI 3 spec: `/api/openapi.yaml`. The API serves both itself, so they work without the frontend. The spec is merged at startup from `internal/httpserver/ui/base.yaml` and the `openapi.yaml` each handler package embeds next to its routes.
