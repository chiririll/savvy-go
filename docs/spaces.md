# Spaces and Roles

All finances live in a **space**: accounts, transactions, categories, tags, currencies, budgets, debts, recurring transactions and automation rules. Spaces are fully separate, each with its own base currency: a personal budget, a family one, a side project.

Switch spaces at the top of the sidebar. Below it:

- **Space** holds what belongs to the current space: accounts, categories, tags, currencies, automation, import, **Recent actions**, backups (admins only) and **Settings**.
- **Account** holds your own sign-in: security, passkeys and API tokens.

A new user starts with no space: create one or accept an invitation. Guests cannot create spaces.

## Creating a space

Use **Create a space** in the switcher. A user with no space gets the same window, and cannot close it.

1. **What a space is**: a short explanation.
2. **Name**, with an optional emoji and color.
3. **Copy from another space?** (only if you belong to one). Pick a source or the defaults, and tick what to copy: currencies, accounts (without balances), categories, tags. This is a one-time copy; to keep categories and tags in step, see [shared categories and tags](#shared-categories-and-tags).
4. **Currencies and accounts**: a base currency, other currencies, and at least one account (copied ones count) with an optional opening balance. Currencies are searched by code, name or symbol.
5. **Categories**, in two groups, expenses and incomes. The default of each type cannot be removed.
6. **Tags**, optional.
7. **Create**: a summary, then the space is made in one step. The last screen can **Invite members**; you can also invite later in the space settings.

Nothing reaches the server before the last step. Progress is kept in your browser, so you can close the window and return, and going back never loses what you edited. A draft belongs to one server install: it is discarded if the browser later talks to a different one (a fresh data directory, another server on the same address).

**When the currency list cannot load.** If the server cannot reach its currency data, the list is a short built-in one and any currency code can be typed. The server retries after 5 minutes; **Retry** in the notice skips that wait (`GET /api/catalog/currencies?refresh=1`), at most once per 10 seconds. A failed retry keeps the data already fetched.

**Default categories and tags.** A new space starts with these presets, named in your language:

- Expense: Housing, Utilities, Subscriptions, Groceries, Eating out, Transport, Health, Fun, Clothes & personal care, Gifts & charity, Travel, Education, Family & kids, Other (the default).
- Income: Salary, Side income, Investments, Gifts, Refunds, Other income (the default).
- Tags: Essential, Subscription, Shared, Business, Vacation.

Renaming a preset stores your own name. Spaces created before this list keep their old presets.

**Emoji and color.** A space can have one emoji and a color (`#rrggbb`), changed later by a space admin in the space settings. They show in the space switcher, the settings header and the admin spaces table; without an emoji the first letter of the name is shown. They are display only: linked spaces and transfers do not carry them, and a space imported from a backup starts without them. Server backups keep them.

**Via the API.** `POST /api/spaces` with only a `name` makes an empty space; `emoji` and `color` are optional. It can also fill the space in one request: `baseCurrency`, `currencies` (codes), `accounts` (`name`, `type`, `currency`, `initialBalance`; at least one when anything is filled in), `categories`, `tags`. Rates come from the server's currency data, and a currency without a known rate is refused. Default expense and income categories are always added. The request creates the whole space or nothing.

## Space roles

| Role       | Can |
|------------|-----|
| **Admin**  | everything an editor can, plus members, invitations, linked spaces, settings, backups, renaming and deleting the space |
| **Editor** | change all finance data and run imports |
| **Viewer** | read data and reports only |

A space always keeps one admin: the last admin cannot leave or be demoted while other members remain.

The members list in the space settings and **Administration → Users** show each person's **last activity**: the latest use of any of their sessions or API tokens, or that they never signed in.

## Recent actions

**Space → Recent actions** lists what was changed in the space, newest first: what (for now transactions and CSV imports), who, when, and from where (the app, an API token, an AI assistant, or automatic for recurring rules).

- A member sees their own changes, a space admin everyone's.
- Neighbouring entries of one bulk call are folded into one row, such as "Created transaction ×500". Click it to see them one by one.
- Filters narrow the list by operation, type and source.
- **Clear log** (space admins) removes all entries for everyone. It cannot be undone and leaves one entry saying who cleared it.
- Rolling changes back is not done on this page, see the [audit log API](api.md#audit-log).

## Server roles

- **Admin**: manages users, single sign-on, signing keys, system settings and server backups. **Administration → Spaces** shows each space's name, size, quota and members, never its finances. Assigning an admin to a space, deleting it or restoring it is written to the space's audit log, visible to its admins.
- **User**: creates spaces, up to the admin's limit.
- **Guest**: registered through an invitation from a non-admin. Joins spaces as editor or viewer, and cannot create or administer spaces. A server admin can promote a guest to user.

## Invitations

Space admins invite people from **Space → Settings** or the last screen of space creation. An invitation has a role, is valid for 7 days and works once. Existing users join directly; new users can register through it if the server admin allows.

How it is sent depends on the server:

| Server | Invite by |
|--------|-----------|
| [Email confirmation](email-and-security.md#email-confirmation) required | email only |
| [Email](email-and-security.md#email) set up | email, or a link to copy: you choose |
| No email | a link to copy |

- **By email**: the link goes only to that address, and registering confirms the address. You choose the language of the email (English or Russian). To invite someone else, revoke and invite again.
- **By link**: you copy it and send it yourself. Anyone with it can use it, and the new account starts unconfirmed. An optional note (up to 100 characters, such as "Kim from work") tells links apart in your list.
- **A link is shown once**, right after it is made. The server keeps no copy: if you lose it, revoke the invitation and make a new one.
- **While creating a space**, people you add are only a list until you finish. Emails go out afterwards and links appear on the last screen.
- **Already a member or invited**: the address cannot be invited again, and a member who opens an invitation link keeps their role. Change roles in the space settings.
- **Cooldown**: after a revoked or expired invitation an address cannot be invited again for 1–2 hours, see [Invitation cooldown](email-and-security.md#invitation-cooldown).

## Linked spaces and transfers

An admin of two spaces can link them in **Space → Settings**; either side's admin can unlink.

Editors of both can then send money between them: in the transaction form, choose the spaces tab next to *Transfer*, then the destination space and accounts. Each side uses its own account's currency.

A transfer is stored in both spaces and signed by both. Every space has its own signing key, kept in its database and included in its backups. A transfer is valid while both spaces are on this server and each one's key signed it. So:

- Moving both spaces to another server (a server backup, or both space backups restored there) keeps their transfers.
- A backup of one space cannot be given a forged transfer without the other space's key.

If a space is restored or the link breaks:

- **Restore from an older backup**: the linked space is untouched. Differing transfers return as **pending** transactions to accept or reject; they do not affect balances.
- **Unlink, only one space moved, or bad signature**: the transfer is **frozen**. It stays in balances but cannot be edited, and syncs again once the spaces are relinked (and, after a move, both are on the server).
- **Transfers from v1.0** were signed by the server. At the first start on v1.1 they are signed again by the spaces' keys, once both spaces are here and the old signature holds.

## Subcategories

A category can sit under a **parent** of the same type, chosen in the category form.

- Groups go one level deep: a parent cannot have a parent, and a category with subcategories cannot be put under another.
- Deleting a parent leaves its subcategories at the top level.
- Names stay unique per type across the whole space, so two parents cannot each have an "Other".
- Budgets do not yet cover a parent's subcategories.

**Categories** lists each subcategory under its parent. Reports and the dashboard fold subcategories into their parent:

- **Dashboard.** *Expenses by category* shows top-level categories only.
- **Structure reports** (income and expenses). The donut and the bars show one entry per parent, split into its subcategories in shades of its colour, with each one's amount and share in the tooltip. Click a parent to open its subcategories; **All categories** goes back. The treemap shows every group at once.
- **Expenses by category** (Reports → Overview). A parent's row is the whole group, compared with the whole group in the earlier period. The arrow lists the subcategories. Clicking a parent opens the transactions of the whole group.

A parent's own transactions show beside its subcategories as *Parent: no subcategory*.

In the API, a category has a `parentId`. The by-category report gives each item's `parentId` and a `parents` list naming them. `categories-summary` totals per top-level category. In `reports/expenses-by-category`, each parent has the group's totals and `children` with the parts; the parent's own transactions are the child with the parent's id.

## Shared categories and tags

Spaces that should use the same categories and tags can join a **sync group** in **Space → Settings → Shared categories and tags**. It needs no link, and works between any spaces you administer. A space is in one group at most.

Categories and tags are switched on separately. While a kind is on, any add, edit, rename, default change or delete in one space is applied to all spaces of the group in one step: if it fails anywhere, it is done nowhere. Items match by name, ignoring case (categories also by type). A category's parent and the default category of each type are shared too.

- **Rights.** Changing categories or tags needs the **editor** role in *every* space of the group. Setting up the group, adding a space and switching a kind on need an **admin** of every space involved. Leaving needs only an admin of that space.
- **Joining.** Spaces must first become identical. The dialog walks through every difference (missing items, different icon, color or default). For each, choose to keep it everywhere or delete it everywhere, and which space's icon and color win. Nothing changes until **Apply**.
- **Deleting.** Deleting a category asks for one replacement: its transactions in every space move there. Deleting a tag removes it from transactions.
- **Leaving.** A space that leaves keeps its categories and tags, which stop following the others. A group left with one space ends.
- **Drift.** A crash, a restored backup or an unavailable space can make spaces differ. At every server start groups are reconciled without asking: whatever one space has and another lacks is added, nothing is deleted, and on a disagreement (icon, color, default category) the space with the lowest id wins.

## Limits

Server admins set these in **Administration → System**: spaces per user (those they administer), size quota per space (overridable per space), kept backups per space, and whether invitations may register new users.
