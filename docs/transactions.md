# Transactions

## Search and filters

The **Filters** button on the Transactions page opens a panel with the search field, date range, accounts, currencies (when the space has more than one), categories and tags. The badge counts the active groups, **Clear** removes them.

- **Search field.** Every word must match the description or the note of a line, in any case. A number also matches the amount of a payment or a line, in the currency of its account: `1879`, `1 879`, `18.79` and `18,79` all work.
- **Filters.** Within one group any chosen value may match; different groups must all match. A transfer matches a currency if either of its accounts uses it.
- The list's **totals** (Income and Expense in the base currency) follow the search and filters.

## Search palette (desktop)

Press **`/`** anywhere (not while typing in a field or with a dialog open), or click **Search** in the header. A phone has no palette; use the Filters panel.

| Key | Does |
| --- | --- |
| `Tab` | complete the keyword or value being typed |
| `↑` `↓` | choose a suggestion or result |
| `Enter` | open the chosen transaction, or accept the chosen suggestion |
| `Ctrl+Enter` (`Cmd+Enter`) or the *Show all* row | show everything found on the Transactions page |
| `Esc` | close |

Plain words search like the search field. Keywords narrow the search:

| Keyword | Example |
| --- | --- |
| `account` | `account:Card` |
| `currency` | `currency:usd,jpy` |
| `category` | `category:Food` |
| `tags` | `tags:food,coffee` |
| `type` | `type:expense` (`income`, `expense` or `transfer`) |

- Names match in any case. Quote a name with spaces: `account:"Cash USD"`.
- Commas separate values, and a repeated keyword adds values. Values of one keyword are alternatives; different keywords must all match.
- An unknown keyword, or a name that does not exist, is searched as plain text.
- The filters the palette applies show in the Filters panel and in the address, so the page can be bookmarked.

Results are ordered by date. The match is marked in yellow; for a match in a line's note, the text around it is shown under the transaction. The palette lists eight results. If at most five more exist they are listed too; otherwise the last row says there are more than 13. It does not count or total every match, so it stays fast on a big space.

## Opening a transaction

Click a row to see it whole: title, date and status, every **payment** (change included), every **line** with its note as formatted markdown, tags, and a **Recurring** badge that links to the rule.

The buttons depend on what you may do: **Edit**, **Confirm**, **Skip** and **Delete** (the last two ask first). **Duplicate** is in the row's menu. On a phone, Skip and Delete are under **⋯**.

The address `?view=<id>` opens this dialog, `?edit=<id>` opens the form.

## The transaction form

**Expense**, **Income** and **Transfer** tabs, plus a square tab for a transfer to a linked space when you can write to one. Switching to a transfer drops what a transfer cannot have: lines, change and all accounts but the first.

- **Title**: plain text, one line.
- **Amount and account.** The amount takes digits and one decimal separator (a comma works), with no more decimals than the currency has. Under each account stands its balance, and once an amount is typed, what it will be after saving (`1.2K → 800`). A red triangle marks a balance that goes negative, and saving then asks first.
- **Formulas.** Any amount takes a formula: `12,5*3 + (40-5)/2`. Numbers, `+ - * /` and parentheses, worked out exactly when you leave the field or press **Enter**, then rounded to the currency's decimals (none for yen, three for dinars, eight for bitcoin). One that does not work (division by zero, a missing bracket, a negative result) stays as typed and the field turns red.
- **Date.** The cross clears it. A transaction with no date or a future date is pending: it moves no balance, and the form says so.
- **Category**, **tags**.
- **Enter does not save.** Use the **Save** button. Enter still opens a select, adds a tag and works out a formula.

Several accounts, change, several categories and line notes are in [Split payments](split-payments.md).

### Transfers

- **Fields.** The amount sent and the source account, then the amount received and the destination. Type the amount received or the **transfer rate** and the other follows. In one currency the amount received equals the amount sent and the rate is 1; neither can be changed.
- **Swap** exchanges the accounts with their amounts and turns the rate over.
- **Commission.** Paid from the source on top of the amount sent, in the source's currency. It is saved as a line in an expense category (or none), so reports count it as spending. The amount received is not reduced by it. It works in one currency too, for a bank's fee on paying a card.
- A transfer has no category, lines or change. It keeps tags.
- **To another space.** Pick the destination space, then one of its accounts. Both amounts and a date are required. It has no commission and no tags, the destination balance is not previewed, and it cannot be edited here.

### Editing

Any expense or income opens in the form with all its payments, change and lines. So does a transfer between two accounts of the space, when it has at most one fee line in its source's currency. A transaction whose lines cover less than its payments opens with an empty default category; saving puts the rest there.

Some transactions open in a **short form** that changes only the title, the tags and each line's category and note. The date, accounts and amounts are shown as text, with the reason they cannot change:

- a payment on a debt: change the amount in the debt;
- one side of a transfer to another space: change the amount and the date in the transfer;
- a transaction the full form cannot show whole (an unusual mix of accounts), since saving it there would lose part of it.

Two do not open at all, and the app says why: a transfer between spaces that is in review, and the next occurrence of a recurring transaction. Confirm or skip the occurrence from the pending list.

## Confirming a pending transaction

**Confirm** asks for the date it is posted on: today, its own date if that is not in the future, or another past day. If posting takes an account below zero, the app asks first.

For the next occurrence of a recurring transaction it also asks for the **real amounts**. Payments and lines come filled with the expected amounts (also the money that arrives, in a transfer between currencies); change the ones that differ, such as a bill at another price.

- Every payment needs an amount above zero.
- A single line that covers the payments follows them and is not asked for. With several lines, or payments in several currencies, each line has its own amount.
- If you change nothing, only the date is sent and the expected amounts stand.

## Recurring transactions

A recurring rule makes a pending transaction on a schedule. Confirm or skip it from the pending list, and the rule makes the next one. Its form is the transaction form, with these differences:

- **No date and no balance preview.** An occurrence is dated by the day it falls on, and you can change the date when you confirm it. A rule cannot move money to another space.
- **Schedule.** Every n days, weeks, months or years, with a start and an optional end. A weekly rule takes a day of the week, a monthly one a day of the month; a shorter month uses its last day. Switching **Active** off pauses the rule.
- **Estimated amount.** Marks the amount as a guess: the row shows **≈**, and you enter the real amount at each confirmation.
- **Amount received left open.** In a transfer between two currencies the amount received can stay empty ("At each run's rate"). Each occurrence works it out from the amount sent and its day's rates, and the rule shows **≈**.
- **A rule that stopped.** When an account it uses is deleted, the rule stops and its row says why. Open it, fix the accounts and tick **Active**.

The form does not open a rule it cannot show whole: one whose account is gone, or one made through the API with another amount left open (an expense whose amount comes from its lines). Change those through the API.

## API and MCP

`GET /api/transactions` takes `q`, `account_ids` (`1,2`) and `currency` (`usd,jpy`) next to the other filters. The MCP tool `list_transactions` takes the same, see [MCP](mcp.md).

- `with_summary=1`: the totals cover only the matching transactions.
- `count=0`: the server does not count every match. `meta.has_more` says whether another page follows, and `meta.total` is only what the page holds.

**`rowAmount`.** Each transaction in a list carries the one figure a row shows: `main` (an amount and its currency), the exact `totals` per currency and `converted`. With several currencies `main` is in the first of them, with the others added at the current rates, so it is an estimate. For a transfer, `rowAmount` is what left and `receivedAmount` what arrived. It is for display only: nothing that books or checks money reads it. `GET /api/recurring` returns the same for each rule, worked out from the template at today's rates, `null` for a template that cannot be read.

**Day totals.** `GET /api/transactions-day-totals` is what each day netted: income less expense per currency, largest first by value in the base currency. It covers every transaction of the day, whatever the paging. A transfer counts only its fee lines, a skipped transaction nothing. It takes the list's filters and needs the days: `dates` (`2026-02-01,2026-02-02`), or both `start_date` and `end_date`. The list shows these under each day heading. The MCP tool is `get_transactions_day_totals`.

Reconciliation points appear as **Reconciled** lines on the **Confirmed** tab when sorted by date, never on the **Pending** tab. See [Accounts and reconciliation](accounts.md#reconciling-balances).
