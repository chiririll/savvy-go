# Plan: envelopes

Status: idea, discussed 15 Nov 2026. Nothing is built. Items marked **proposed** wait for the owner's decision.

## Goal

Money that sits in the accounts can be marked for a purpose. An **envelope** says "1 000 EUR and 40 000 RSD are for the vacation" and names the accounts that money may come from. The app shows how much of each envelope the accounts cover today and how much money in each account is left unmarked.

Envelopes have a priority. A lower envelope gets only what the higher ones left, so one goal is filled before the next.

## Decided (15 Nov 2026)

- **Computed, not stored.** No money is moved and no allocation is saved. The fill is worked out from the current balances every time it is read, like a balance itself.
- **No conversion.** A target is an exact amount in one currency and is filled only from accounts in that currency. An envelope that needs several currencies has one target per currency. Rates are never read.
- **Sources** are accounts of type bank, cash or crypto. Credit, debt and space accounts are refused. An inactive account gives nothing.
- **Name**: "envelope" in the UI, the API and the tables.

## Terms

- **Envelope**: a name, a priority, one or more targets and an ordered list of sources.
- **Target**: an amount in one currency. At most one per currency in an envelope.
- **Source**: an account the envelope may take from, with an optional **cap** in the account's currency ("at most 300 from Cash").
- **Assigned**: the part of an account's balance that envelopes took. **Unassigned** is the rest.
- **Filled**: what a target got. A target is **complete** when filled equals its amount; an envelope is complete when all its targets are.
- **Closed**: switched off by hand (the goal was reached and spent, or dropped). A closed envelope takes nothing.

## Checked in code (15 Nov 2026)

- Budgets are spending limits per period over categories and tags (`internal/ledger/budget.go`). They convert spending to the budget currency with stored rates. Envelopes share nothing with them but the page.
- An account's current balance is derived: the latest reconciliation point or the initial balance, plus later payments (`Accounts.Balance` in `internal/ledger/account.go`). `Accounts.All` returns accounts with that balance loaded.
- Accounts keep a manual order in `sort_order` and have `Accounts.Reorder`. Envelopes use the same pattern for priority.
- `CurrencyInUse` in `internal/db/repo/ledger/ledger.go` counts accounts and budgets. It must count envelope targets too.
- An account with payments cannot be deleted (`Accounts.Delete`).
- Budgets are not in the audit log (`internal/ledger/audit.go` has no budget entries).
- The latest space migration is `0002_category_parent.sql`. The account passthrough plan also wants `0003`; whichever lands first takes it.

## Design

### The fill

Each currency is worked out on its own. All amounts are integer minor units of that currency; nothing is rounded.

1. For every source account, free money starts as its current balance, or 0 when the balance is negative.
2. Take the open envelopes in priority order.
3. For each target of the envelope, go through the envelope's sources in that currency, in their order. From each take the smallest of: the account's free money, the source's cap, what the target still needs. Subtract it from the account's free money.
4. What is still free in an account is its unassigned money.

Example. Card 1 000 EUR, Savings 800 EUR, Cash 60 000 RSD.

| # | Envelope | Targets | Sources in order | Takes | Result |
|---|---|---|---|---|---|
| 1 | Rent buffer | 600 EUR | Card | 600 from Card | complete |
| 2 | Vacation | 1 000 EUR, 40 000 RSD | Savings, Card, Cash | 800 from Savings, 200 from Card, 40 000 from Cash | complete |
| 3 | Laptop | 900 EUR | Card, Savings | 200 from Card | 200 of 900, not complete |

Unassigned: 20 000 RSD in Cash.

Properties:

- For every account, assigned plus unassigned equals the balance (when it is not negative). Envelopes can never hold more than the accounts do.
- The result follows the balances: an expense, a reconciliation point or a changed initial balance can make a complete envelope incomplete again. Nothing has to be repaired by hand.
- The fill is greedy. A higher envelope may take from an account a lower one needed, even if the higher one had another source. This is kept on purpose: the reason is easy to show ("short by 700: Vacation took 200 from Card"). The order of sources is the user's tool to steer it.
- There is no total progress for an envelope with several currencies, because that needs a rate. Progress is shown per target, and the envelope as "1 of 2 complete".

### Rules checked on save

- At least one target; each amount is positive and has no more decimals than its currency (refused, not rounded).
- Every target has at least one source in its currency, and every source's currency has a target.
- A source is an active or inactive account of type bank, cash or crypto. An account appears once per envelope.
- A cap is positive, in the account's currency.

### Accounts that change later

- **Deactivated**: stays a source and gives nothing. The UI marks it.
- **Deleted**: its source rows go with it. A target left with no source stays, unfilled, and the UI says it has no source.
- Envelopes do not block any account or transaction action.

### Schema

A new additive migration in `internal/migrate/sql/space/`.

```sql
CREATE TABLE envelopes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    -- Priority: lower fills first.
    sort_order INTEGER NOT NULL DEFAULT 0,
    closed_at TEXT,
    created_at TEXT,
    updated_at TEXT
) STRICT;

CREATE TABLE envelope_targets (
    envelope_id INTEGER NOT NULL REFERENCES envelopes(id) ON DELETE CASCADE,
    currency_id INTEGER NOT NULL REFERENCES currencies(id),
    amount INTEGER NOT NULL CHECK (amount > 0),
    PRIMARY KEY (envelope_id, currency_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX envelope_targets_currency_idx ON envelope_targets (currency_id);

CREATE TABLE envelope_sources (
    envelope_id INTEGER NOT NULL REFERENCES envelopes(id) ON DELETE CASCADE,
    account_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    -- In the account's currency. NULL: as much as the target needs.
    cap INTEGER CHECK (cap IS NULL OR cap > 0),
    PRIMARY KEY (envelope_id, account_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX envelope_sources_account_idx ON envelope_sources (account_id);
```

### Backend

- In `internal/ledger`, next to budgets: it needs accounts, balances and currencies, and nothing above the ledger.
- The fill is a pure function: envelopes and account balances in, per target the filled amount, per source the amount taken, per account assigned and unassigned out. No database, no clock.
- `Envelopes` service: list (with the fill), by id, create, update, delete, close and reopen, reorder. Targets and sources are replaced as a whole on update, like a budget's categories.
- Repository in `internal/db/repo/ledger`, queries in `internal/db/queries/space/envelopes.sql`.

## API and MCP

- `internal/httpserver/api/envelopes` with its own `openapi.yaml`: `GET /envelopes`, `POST /envelopes`, `GET`, `PUT`, `PATCH`, `DELETE /envelopes/{id}`, and a reorder route shaped like the accounts one.
- `GET /envelopes` returns the envelopes in priority order with their fill, and a list of source accounts with balance, assigned and unassigned. The accounts response itself does not change.
- MCP: `list_envelopes` and write tools for create, update, delete and reorder.

## UI

- **proposed**: a tab **Envelopes** on the Budgets page, like the tabs of the Accounts page.
- The list is in priority order and is reordered by drag. A row shows the name, one progress bar per target with `filled / amount` in its currency, and the state (complete, not complete, closed).
- Opening a row shows where the money comes from: per source the amount taken and the cap, and for a short target which higher envelopes took from its sources.
- The form: name, targets (amount and currency), sources (account, optional cap, order). The account list offers only accounts in the currencies of the targets.
- **proposed**: the Accounts page shows the unassigned amount under the balance of an account that is a source.
- New keys in `locales/en` and `locales/ru`.

## Order of work

Each step ends with its tests green. Failing test first.

1. **The fill.** The pure function with table tests: priority, source order, caps, two currencies in one envelope, a negative balance, an inactive account, a closed envelope, a target with no source.
2. **Schema and repository.** The migration, `sqlc`, repo methods, `CurrencyInUse`. Tests with `db/dbtest`, and a migration test.
3. **Service.** `Envelopes` in `internal/ledger` with the save rules. Seed data in `internal/seed`.
4. **API and MCP.** Routes, DTOs, OpenAPI, tools, `lib/backend-contract.test.ts`.
5. **Frontend.** The tab, list, form and details; the unassigned amount on the Accounts page. Types with `tsc`, unit tests; stories run on the remote Docker.
6. **Docs.** New `docs/envelopes.md`; `docs/accounts.md`, `docs/api.md`, `docs/mcp.md`.

## Not in the first version

- A target date with "needed per month".
- History of the fill. The balances of a past day are known, but the envelopes of that day are not.
- Notifications when an envelope becomes complete or stops being complete.
- A link from an envelope to a spending budget, to follow what was spent on the goal.
- An envelope with no amount ("everything in this account").

## Open questions

- **Permissions.** Proposed: reuse the `budgets` resource, so roles and API tokens need no change. The alternative is a new `envelopes` resource in `internal/auth/permissions`, which lets a token read budgets without seeing balances per account. Not decided.
- **Audit and Recent actions.** Proposed: none, as for budgets.
- **Which balance.** Proposed: the balance the Accounts page shows. Check whether that includes pending transactions, and whether envelopes should.
- **Dashboard.** Should the top panel show the unassigned total per currency?
