# AI assistants (MCP)

Go Savvy has a built-in [MCP](https://modelcontextprotocol.io) server. An AI assistant such as Claude can read your finances and answer "what did I spend on food last month?". It is **read-only** by default; you can also [let it change data](#letting-it-change-data) ("add 12 EUR for lunch today").

Endpoint: `https://your-savvy.example/mcp`

## Connect Claude on the web

Claude's servers call your instance over the internet, so it needs a public `https://` address set as `app_url` (see [Deployment](deployment.md#configuration)). An instance only on your home network is unreachable.

1. As administrator, choose how Claude identifies itself, see [Ways to connect an app](#ways-to-connect-an-app). The simplest is **Allow a new app for 5 minutes** in **Administration → Security**.
2. In Claude, open **Settings → Connectors → Add custom connector** and enter the endpoint. For an [own client](#own-client), enter its client ID (and secret) in the advanced settings.
3. On the Go Savvy page that opens, sign in if needed, **choose the spaces** the app may read and press **Allow access**.

The connection appears in **Account → API tokens** as a token named `MCP: …`. Revoke it there to cut the assistant off at once.

**Other clients.** Anything that supports remote MCP servers with OAuth connects the same way. Without OAuth, send an API token as `Authorization: Bearer svy_…`.

## Ways to connect an app

An administrator decides in **Administration → Security** which of the three ways are open.

| Way | Setup | Notes |
|-----|-------|-------|
| [Dynamic registration](#who-may-register-an-app) (DCR) | Press **Allow a new app for 5 minutes** | Works with most clients. One app per click |
| [Metadata document](#metadata-documents) (CIMD) | Add the host to **Apps that identify themselves by URL** | The app's `client_id` is a link to a JSON document it hosts. Nothing is registered by hand |
| [Own client](#own-client) | Create it under **Own client** | You give the app a client ID and, if needed, a secret |

### Metadata documents

The app uses an `https://` link as its `client_id`. The server downloads the document at that link to learn the app's name and redirect addresses.

- **Off until you allow a host.** The host list starts empty, and only an administrator can add to it. Enter a bare host name such as `claude.ai`: no `https://`, path, port or wildcard. Matching is exact. While the list is empty the server does not advertise the feature.
- **Removing a host** cuts off every app that came from it at once. Its tokens stop refreshing.
- **The document** must name the same URL as its `client_id`, give 1 to 10 valid redirect addresses and not ask for a client secret (`token_endpoint_auth_method` is `none` or missing). At most 5 KB.
- **Fetching** is `https` only, with no redirects, a 5 second limit, and never to a private, loopback or link-local address.
- **Caching** follows the document's `Cache-Control: max-age`, kept between 5 minutes and 24 hours (an hour if absent).
- **Check the host.** Anyone can write a document that calls itself "Claude", so the consent page also shows the host the app identifies itself from.

### Own client

For an app that asks for an OAuth client ID in its own settings. Under **Own client** enter a name and the redirect addresses the app will use, one per line. For Claude on the web that is `https://claude.ai/api/mcp/auth_callback`.

- **Requires a client secret**: the server generates a client ID and a secret and shows both **once**. Without it, only a client ID is made and the app relies on PKCE alone.
- The secret is stored as a hash. If it is lost, create a new client.
- The app sends the secret as `client_secret_basic` (an `Authorization: Basic` header) or `client_secret_post` (a form field), for the first sign-in and every renewal.
- These clients are not removed when idle. **Disconnect** deletes one.

## Who may register an app

- An app can register itself only while the window is open. It closes after 5 minutes or after one app registers.
- While closed, the server does not advertise registration and `/oauth/register` answers `404`. Connected apps keep working.
- The app registers once; every user can then connect it. **Allow access** gives the app that user's own access to the spaces they chose, nothing more. The consent page offers the same presets as API tokens: Viewer (default), Editor, Admin or Custom.
- The consent page shows where your browser will be sent back to. Check it before you allow.

**Registered apps** in **Administration → Security** lists every app and how it came (registered itself, metadata document, created by admin). For apps that registered themselves it shows what the server saw, so you can check it is the one you expected:

| Detail     | Meaning |
|------------|---------|
| IP address | Where the registration came from. Claude on the web registers from Anthropic's servers, not your browser. Behind a proxy it is only as reliable as the proxy's forwarding headers |
| Client     | The `User-Agent` the app sent |
| Origin     | The `Origin` header, if sent |
| Returns to | The redirect addresses it registered |
| Registered | When |

**Disconnect** deletes the app and revokes all its tokens for all users. It must register again in a new window.

The server log records `oauth app registered`, `oauth client created`, `oauth client metadata rejected` and `oauth app removed`.

## What an assistant can see

It acts as you, but only in the spaces you chose, within your role there and what you ticked. Spaces you create or join later do not exist for it.

- **Can use**: accounts, categories, tags, currencies, transactions, budgets, envelopes, debts, automation rules and reports.
- **Cannot see**: members, settings, links, transfers or recurring transactions.
- It sees only the tools its connection may use. A call outside the grants fails with an error naming the missing permission.
- Amounts keep their own currency; the assistant is told never to add amounts of different currencies.
- Access tokens last an hour and renew in the background. A connection unused for 30 days ends.

| Tool | Returns |
|------|---------|
| `list_spaces` | your spaces and your role in each |
| `list_accounts`, `list_categories`, `list_tags`, `list_currencies` | reference data of a space. `list_accounts` takes `type` (one or several, such as `credit`); a credit card comes with its terms, available credit, last statement and status |
| `get_balance`, `get_balance_history` | balances at the end of a day (`at`, default today), or of every day from `from` to `to`, for all active accounts with a total or just `account_ids`. Opening balance plus confirmed payments, shaped like the balance chart, with `native_data` in the account's own currency |
| `list_transactions`, `get_transaction` | transactions; filters (dates, type, status, accounts, currencies, categories, tags) and free-text search `q` (description, item names, or an amount in the account's currency); pages of up to 100 |
| `get_transactions_summary` | transaction totals |
| `get_transactions_day_totals` | what each day netted per currency, over every transaction of the day; give `dates`, or `start_date` and `end_date`; takes the filters of `list_transactions` |
| `list_reconciliations` | [reconciliation points](api.md#reconciliation-points) per account and date: `actualBalance`, `expectedBalance`, `difference` (also in the base currency); filter by `account_ids`, `from`, `to` |
| `list_budgets` | budgets with progress |
| `list_envelopes` | [envelopes](envelopes.md) in priority order: per target what the accounts cover now, and per source account the assigned and unassigned part of its balance |
| `list_debts`, `get_debts_summary` | debts and totals |
| `list_automation_rules`, `get_automation_rule`, `get_automation_rule_logs` | rules and what they did |
| `get_report` | overview, money flow, expenses by category, cash flow, net worth and other reports |

**`fields`.** `list_transactions`, `get_transaction`, `list_accounts`, `list_categories`, `list_tags`, `list_budgets`, `list_debts` and `list_currencies` take `fields`: the keys to keep of each item, such as `id`, `date`, `payments.accountId`, `payments.amount` (a dotted path picks inside a nested object or list). It keeps the answer small, so a long period fits. Misspelled keys of a transaction are refused; elsewhere they match nothing.

## Letting it change data

On the consent page pick **Editor** or **Admin**, or tick Write and Delete under **Custom**, per part of a space (for example write on transactions only). **Allow access** then asks once more and lists what can change.

| Tool | Needs | Does |
|------|-------|------|
| `create_transaction`, `update_transaction`, `confirm_transaction`, `skip_transaction`, `duplicate_transaction` | transactions: write | record, change or settle a transaction with its payments and lines, see [Transactions](api.md#transactions) |
| `create_transactions`, `update_transactions` | transactions: write | the same for up to 500 at once, all or none. Use them instead of a loop. An update item is an `id` plus the fields that change; the call gets one `batch_id`, so `rollback_actions` can undo it whole |
| `find_similar_transactions` | transactions: write | before adding a statement or receipts, finds entered transactions that look like each item and says why. Stores nothing, but needs write permission because the request has a body |
| `delete_transaction` | transactions: delete | remove a transaction |
| `create_account`, `update_account` | accounts: write | add or change an account |
| `reconcile_account` | accounts: write | pin accounts to their real balance on a date (`date`, `accounts`: list of `account_id`, `actual_balance` as text, optional `note`). Creates no transaction; the answer shows the expected balance and the `difference` |
| `create_credit_card`, `update_credit_card` | accounts: write | a credit card with its limit, statement day and grace days, see [Credit cards](credit-cards.md) |
| `create_category`, `update_category`, `set_default_category` | categories: write | add or change a category |
| `create_tag`, `rename_tag` | tags: write | add or rename a tag |
| `create_currency`, `update_currency`, `set_base_currency` | currencies: write | add a currency, change its rate or the base currency |
| `create_budget`, `update_budget` | budgets: write | add or change a budget |
| `create_envelope`, `update_envelope`, `reorder_envelopes` | budgets: write | add or change an [envelope](envelopes.md) (`closed` switches it off), or set the priority |
| `create_automation_rule`, `update_automation_rule`, `toggle_automation_rule`, `test_automation_rule` | automation: write | add, change, switch or try a rule |
| `delete_automation_rule` | automation: delete | remove a rule |
| `create_debt`, `update_debt`, `add_debt_payment`, `collect_debt`, `reopen_debt` | debts: write | record a debt or payment, or reopen it |
| `delete_reconciliation` | accounts: delete | remove a reconciliation point |
| `delete_account`, `delete_category`, `delete_tag`, `delete_currency`, `delete_budget`, `delete_envelope`, `delete_debt`, `delete_credit_card` | that part: delete | remove it |

- The tools are the [API](api.md) operations made with the connection's token: same checks, errors and role limits. Amounts are exact decimals sent as text, in the account's currency.
- Give a new transaction an `external_id` (a receipt number, say) and a retry fails instead of adding a duplicate, see [External id and duplicates](api.md#external-id-and-duplicates).
- Delete tools are marked destructive, so clients such as Claude ask before running them.
- Rules run by themselves on later transactions and can move money between accounts. Grant automation write only to an assistant you trust.
- Changes look like yours in the app.

## Taking changes back

A connection without Delete cannot remove a wrong transaction it just made. So every change an assistant makes is logged, and it can take back **its own** changes:

| Tool | Needs | Does |
|------|-------|------|
| `list_my_actions` | audit: read | the changes made with this connection, newest first, each with `rollbackable` and, if not, `rollbackBlockedReason` |
| `rollback_actions` | audit: write | undo entries by `ids`, or a whole bulk call by `batch_id`. A created transaction is removed; a changed or deleted one is put back exactly as it was |

- A connection sees and undoes only its own entries, not another connection's, a personal token's or yours from the app.
- **Refused, with nothing undone**, when the same transaction was changed again afterwards by anyone. If that was the assistant itself, it undoes the newest change first. What you did by hand stays.
- Undoing a delete needs the transaction's account, categories and tags to still exist, and its `external_id` to be free.
- Undoing is itself logged and cannot be undone; make the change again instead.
- `rollback_actions` is marked destructive, so clients ask first.
- The Editor preset includes the audit permission. Connections made before it existed lack it until you add it with the pencil.
- What is logged, and what is not yet, is in [Audit log](api.md#audit-log).

## Changing a connection later

No need to reconnect. In **Account → API tokens**, press the pencil next to the `MCP: …` connection and change its spaces or permissions. Only parts of a space that the tools use can be granted.

Removing access is immediate. Added access works from the next request, with no new consent screen, though the assistant may need a moment or a reconnect to refresh its tool list.

## How it works

Sign-in uses OAuth 2.1 with PKCE. Discovery documents: `/.well-known/oauth-protected-resource` and `/.well-known/oauth-authorization-server`. Behind a reverse proxy, forward `/mcp`, `/oauth/*` and `/.well-known/*` like everything else.

## Testing the sign-in locally

To check OAuth on a server, including one on `localhost`, run the test app from the source tree:

```bash
go run ./cmd/oauth-probe -server http://localhost:8080
```

1. In **Administration → Security**, allow a new app.
2. Run the command. It registers, prints an address and opens it in your browser. Sign in and press **Allow access**.
3. It catches the redirect on a free `127.0.0.1` port and prints `PASS` or `FAIL` for discovery, registration, code exchange, a spent code being refused, a call to `/mcp` and a token refresh.

Notes:

- `go tool mage probe:oauth` does the same; set `OAUTH_SERVER` to change the address.
- Pass the address exactly as `app_url` spells it: `localhost` and `127.0.0.1` are different issuers, and the probe stops if they differ.
- Flags: `-no-browser` only prints the address, `-port` fixes the redirect port.
- Disconnect the probe under **Registered apps** when done.
