# Plan: money flow chart

Status: first version implemented for [#79](https://github.com/chiririll/savvy-go/issues/79). It uses one shared **Kept** node with amounts shown in each account's tooltip, ignores change payments, and leaves cross-space transfer links out. The proposed alternatives below remain open.

## Why

The previous money flow chart (the Sankey on the reports overview, also the MCP `money_flow` report) drew income categories on the left, expense categories on the right and savings as the remainder. It split every income category over every expense category in proportion to that expense's share of total income. "Salary → Rent" was salary × rent ÷ income, not a recorded flow.

Two defects on top:

- When expenses exceed income, savings is clamped to zero but the out-links of each income node still add up to income × expenses ÷ income, so the node tooltip shows more than the real income.
- With zero income (an expense-only month, common in a new space) there are no links and the card says "No data" although expenses exist.

## Goal

The chart shows flows that exist in the data: **where money came in, which account it went through, and what it was spent on**. Every link is a sum of real payments or lines. The reader can answer "which account does my cash spending drain", "how much of what landed on Card stayed there", "where did the transfers go".

## Decided (15 Nov 2026)

- **Three columns**: income categories → accounts → expense categories. The middle column makes the flows real: a payment names its account.
- **Keep the Sankey.** The form is right once the data is. The endpoint, the DTO and the MCP report keep their names; only the meaning of nodes and links changes. ECharts draws any acyclic graph, so the component needs little change.
- **Base currency** for every amount, like every other report. Each line and payment is converted at its own currency's rate, as `internal/db/filter` does. Money stays `money.Money`.
- **Subcategories roll up** into their parent in the right column, as in `ExpensesByCategory`, with the children available for a drill-down later.

## Links and nodes

| Link | From → to | Value |
|---|---|---|
| **Income** | income category → account | positive payments on that account in income transactions, by the category of the lines |
| **Spending** | account → expense category | negative payments on that account in expense transactions, and transfer commissions, by the category of the lines |
| **Transfer** | account → account | the amount sent between two accounts of the space. The receiving side is not a second link |

Two computed nodes keep every account balanced:

- **Kept** (**proposed** name): what came into an account in the period and did not leave it. On the right.
- **From balance**: what left an account beyond what came in. On the left, so an expense-only month still has flows.

### The balance of an account node

In a Sankey a node's in-flow should equal its out-flow, or the drawing misleads. For an account in the period:

- in = income links + transfers received + **from balance**
- out = spending links + transfers sent + **kept**

Exactly one of the two is non-zero per account: kept when in > out, from balance when out > in. Both are computed, not read from the balance table, so the chart works without reconciliation points. An account with neither income nor spending in the period is left out.

Credit accounts behave the same: paying the card is a transfer link bank → credit, the card's expenses are spending links, and "from balance" on the card is the debt that grew.

### Attributing lines to accounts

Reports follow lines, balances follow payments, and inside one transaction no stored link ties a line to a payment. With several of both, the line amounts have to be shared across the payments. This is the one allocation the chart makes. It is bounded to a single transaction, which keeps it honest: that transaction's money really did go through those accounts, in those amounts, for those categories.

Per transaction:

1. Take the payments of the sign of the transaction's type (negative for an expense, positive for an income). Change payments are ignored, as reports already ignore change.
2. Take the lines. Convert both sides to the base currency at their currency's rate.
3. With one payment, every line goes to its account. With one line, it is shared across the payments by their amounts.
4. With several of both, each line is spread over the payments in proportion to their amounts in the base currency, using `portion` so the rounding is the same as elsewhere.
5. A line without a category goes to an "Uncategorised" node of its type, as in the other reports.

The links carry the sums by (category, account). Differences of rounded cumulative portions preserve each converted line amount. Summing individually converted lines can still differ by rounding from `totals.income` and `totals.expenses`, which convert and round the aggregates once.

**Service accounts.** A debt lend, borrow, payment or collection has no lines and never reaches the report. A transfer to another space is drawn as a transfer link to a node named after the linked space (**proposed**).

### Example

One month, EUR base. Salary 2 000 to Card. Freelance 500 to Cash. Transfer 600 Card → Savings. Rent 800 from Card, Groceries 300 from Card and 150 from Cash, Cafe 100 from Cash.

| Link | Value |
|---|---|
| Salary → Card | 2 000 |
| Freelance → Cash | 500 |
| Card → Savings (transfer) | 600 |
| Card → Rent | 800 |
| Card → Groceries | 300 |
| Cash → Groceries | 150 |
| Cash → Cafe | 100 |
| Card → Kept | 300 |
| Cash → Kept | 250 |
| Savings → Kept | 600 |

Card: in 2 000, out 600 + 800 + 300 + 300 = 2 000. Savings: in 600, out 600. Groceries drain both accounts, 600 moved to savings, and 1 150 stayed in the accounts in total. That is income 2 500 minus expenses 1 350: the savings figure of the metric cards, now with a place.

## Design

### Data

Two new queries in `internal/db/filter`, next to `SumGroupedByCategory`:

- `FlowRows(ctx, db, w ReportWhere, base)`: matching lines and same-sign payments grouped by confirmed transaction, without joining each line to every payment. It includes local transfer fees as expense lines on the sending account. Attribution is done in Go using `portion`.
- `TransferRows(ctx, db, w, base)`: confirmed local transfers in the range with source account, destination account and amount sent, excluding fees, in base currency.

`ReportWhere.AccountIDs` keeps its meaning: a transaction with a payment on one of the chosen accounts. The category and tag filters apply to income and expense transactions; a transfer passes the tag filter and ignores the category filter.

### Service

`MoneyFlow` in `internal/reports/flow.go` is rewritten as a small graph builder.

- **Nodes** have a `Kind` (`income`, `account`, `expense`, `kept`, `fromBalance`, `transfer-space`) besides name and colour. Account nodes get the account's colour if it has one, categories their own.
- **Names** are made unique as today (an account and a category may share one). The UI keeps localising the special nodes by a fixed key: `__kept__` and `__from_balance__` join, `__savings__` goes.
- **`links()`** emits income, spending and transfer links from the attributed sums, then per account one of kept or from balance.
- **`Totals`** keeps `Income`, `Expenses` and `Savings` (income minus expenses; it may be negative now, shown as "drawn from balance"). Added: `Transferred`, the sum of transfer links.

The money rules of `AGENTS.md` hold: no float, `portion` for every split, totals folded once in `internal/db/filter`.

### Cycles

The ECharts sankey refuses cycles.

- **Opposite transfers** between the same two accounts are netted into one link in the direction of the larger sum.
- **A longer cycle** (A → B → C → A) is rare. The builder detects it with a depth-first walk, removes the smallest transfer link in the cycle and reflects that amount in the two accounts' kept/from-balance calculations instead. `Totals.Transferred` sums only the transfer links still displayed after netting and cycle breaking; income, expenses and savings are unchanged.

A test covers both. A transfer Card → Savings plus spending from Savings in the same period is no cycle: Savings is simply an account node with in and out links.

### API and MCP

- `GET /spaces/{space}/reports/money-flow` keeps `nodes`, `links`, `totals` and `currency`, and adds the required boolean `hasActivity` to distinguish no matching activity from an empty graph after transfers net to zero. Each node gains `kind` and nullable `entityId`; `totals` gains `transferred`. Update the OpenAPI in `internal/httpserver/api/reports/openapi.yaml` and `lib/backend-contract.test.ts`.
- MCP `get_report` with `money_flow` returns the same. The tool description says what the links are, so an assistant does not read "Card → Rent" as a budget.

### UI

- `SankeyDiagram.tsx`: the three columns come from the graph, with no layout change. Account labels show names only. The account tooltip shows the kept or from-balance amount when it is non-zero.
- **Subtitle**: from "Where your money comes from and where it goes" to one that names the columns, such as "Income, the accounts it passed through, and what it paid for" (**proposed** wording, both locales).
- **Clicks** open the transactions list: a spending link filtered by the account **and** the category (today it searches the category name), a transfer link by both accounts and type transfer, an income link by the account and the income category.
- **Tooltip** of a node says its kind ("Account", "Income category", "Kept in account").
- **Empty state** only when the period has no confirmed income, expense or transfer at all.
- **Stories**: a three-column example, an expense-only month, a deficit month, a cycle netted.

### Docs

- `docs/api.md`: the money flow report section gets the node kinds and the attribution rule in two sentences.
- `docs/mcp.md`: unchanged list; the tool description covers it.
- `docs/plans/backlog.md`: the item and its open question are replaced by a link to this plan.

## Order of work

Each step ends with its tests green. Failing test first.

1. **Attribution.** A pure function in `internal/reports`: lines and payments of one transaction in, (category, account, amount) rows out. Table tests: one payment several lines, one line several payments, several of both, change ignored, uncategorised line, two currencies.
2. **Queries.** `FlowRows` and `TransferRows` with `db/dbtest`: filters by account, category and tag; pending and skipped excluded; commission counted as spending; debt and space accounts excluded or mapped as decided.
3. **Graph.** `MoneyFlow` rewritten: nodes with kinds, kept and from-balance per account, netting, cycle breaking. `TestMoneyFlowSplitsIncomeAcrossExpenses` is replaced by tests on the example above, a deficit month, an expense-only month and a cycle.
4. **API and MCP.** DTO, OpenAPI, contract test, tool description.
5. **Frontend.** Component, click targets, localisation keys in `locales/en` and `locales/ru`, stories (run on the remote Docker), `tsc` and unit tests.
6. **Docs and backlog.**

## Not in the first version

- A drill-down from a parent expense category into its children on the chart. It would need separate child nodes and a way back.
- A period-over-period comparison. A Sankey has no good way to show it; the metric cards do.
- A per-currency view without conversion. Could be a toggle later, with one chart per currency.
- Tags as a column.

## Open questions

- **Kept per account or one node.** Per account shows where savings sit, which is the point of the middle column; one shared node makes a shorter right column. Proposed: per account, named after it, in a "kept" style, with the total in `totals.savings`.
- **Transfers to another space.** Proposed: a node named after the linked space on the right. Alternative: leave them out, as the other reports do, and count the money as kept.
- **Change.** Change on another account is a positive payment in an expense. Reports ignore it; here it would show as money arriving in the change account from nowhere. Proposed: ignore it and accept that the change account's kept figure is a little low. Alternative: a link from the paying account to the change account.
- **Name of the kept node.** "Kept", "Stayed", "Retained" or "Saved".
