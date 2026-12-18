# Plan: envelopes

Status: built. Written as an idea on 15 Nov 2026; the second round is in [envelopes-v2.md](envelopes-v2.md). How envelopes work (the fill, the example, the save rules, the API) is in [../envelopes.md](../envelopes.md) and is not repeated here. This file keeps the decisions and what was left out.

## Decided (15 Nov 2026)

- **Computed, not stored.** No money is moved and no allocation is saved. The fill is worked out from the current balances on every read, like a balance itself.
- **No conversion.** A target is an exact amount in one currency, filled only from accounts in that currency. Rates are never read.
- **Sources** are bank, cash or crypto accounts. Credit, debt and space accounts are refused. An inactive account gives nothing.
- **Greedy on purpose.** A higher envelope may take from an account a lower one needed, even if it had another source. The reason stays easy to show ("short by 700: Vacation took 200 from Card"), and the order of sources is the user's tool to steer it.
- **Never blocks.** Envelopes block no account or transaction action. A deleted account takes its source rows with it; a target left with no source stays, unfilled.
- **Name**: "envelope" in the UI, the API and the tables.
- **Permissions**: the `budgets` resource, so roles and API tokens need no change. The alternative was an `envelopes` resource in `internal/auth/permissions`, which would let a token read budgets without seeing balances per account.
- **Audit and Recent actions**: none, as for budgets.

## Where it lives

- **Fill**: a pure function in `internal/ledger`, next to budgets. Envelopes and account balances in; per target the filled amount, per source the amount taken, per account assigned and unassigned out. No database, no clock.
- **Service**: `Envelopes` in `internal/ledger`. Targets and sources are replaced as a whole on update, like a budget's categories. Priority is `sort_order`, as for accounts.
- **Storage**: `envelopes`, `envelope_targets` and `envelope_sources` in `internal/migrate/sql/space/0002_category_parent.sql`; queries in `internal/db/queries/space/envelopes.sql`. `CurrencyInUse` counts envelope targets.
- **API**: `internal/httpserver/api/envelopes`. The accounts response itself did not change.

## Not in the first version

- A target date with "needed per month".
- History of the fill. The balances of a past day are known, but the envelopes of that day are not.
- Notifications when an envelope becomes complete or stops being complete.
- A link from an envelope to a spending budget, to follow what was spent on the goal.
- An envelope with no amount ("everything in this account").

## Open questions

- **Which balance.** The fill uses the balance the Accounts page shows. Check whether that includes pending transactions, and whether envelopes should.
- **Dashboard.** Should the top panel show the unassigned total per currency?
