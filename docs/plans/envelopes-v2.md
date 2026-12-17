# Plan: envelopes, second round

Status: discussion, 15 Nov 2026. Nothing is built or decided. **owner** marks the owner's ideas as stated, **proposed** a suggestion that waits for the owner, **Qn** an [open question](#open-questions).

Follows [envelopes.md](envelopes.md), the first version, which is built. What the app does today is in [../envelopes.md](../envelopes.md).

## Why

- **The page.** The owner is not satisfied with it, and envelopes are not budgets, so they should not live under Budgets.
- **The mechanic.** The fill is computed and nothing is stored. The owner cannot say "I put 200 into Vacation" or "I took 50 out", and there is no history. Saving goals need both.

The mechanic decides what the page must show, so Q1 to Q4 come before most of the page work.

## What the owner asked for (15 Nov 2026)

1. Envelopes move to a page of their own.
2. The list is ugly.
3. The flow chart animation is too slow.
4. The treemap order is reversed.
5. The plates (totals) are spread between the views.
6. A total overview of the envelopes as a donut chart.
7. Envelopes as tiles, not a list: each one an envelope with its accounts inside. A click opens a modal with the details and, maybe, statistics.
8. Manual envelopes: the owner logs money going in and out.
9. Several envelopes can stack on one.
10. Later, maybe: goals for saving money.

## Terms

- **Automatic envelope**: today's envelope, filled from the balances by priority.
- **Manual envelope**: its content is what the owner logged.
- **Move**: one logged entry of a manual envelope: money marked into it, out of it, or from one envelope to another. Not a transaction; changes no balance.
- **Held**: what the moves of a manual envelope add up to. **Backed**: the part of it the account's balance covers today.
- **Stack**: the envelopes on one account, in priority order.
- **Goal**: an envelope with a target and a date.

## Part 1: the page

### What is wrong today

Found in the code, not seen on screen (stories run on the remote Docker).

- **List** (`EnvelopeProgress.tsx`). The only feed that does not follow the Budgets and Debts row: a 24 px bar with 11 px text inside, a different bright color per row, no amount column, the same icon on every row. A two-currency envelope reads `EUR have | JPY have | EUR left | JPY left`, and the "left" parts do not name their currency.
- **Flow animation.** Each zoom remounts the chart (`key={zoom.step}` in `EnvelopeFlow.tsx`), so ECharts replays its sankey intro (1 s, linear) on top of the 300 ms CSS zoom.
- **Treemap order.** The tiles run from the top-left in priority order, but `flex-col-reverse` in `EnvelopeTreemap.tsx` puts priority 1 at the bottom of the account columns (Q6).
- **Plates.** "In envelopes" and "Not covered" exist only in Flow and Treemap (`EnvelopeCurrencyPanel.tsx`). The List shows another number, the free money, as a line of text (`FreeNote` in `EnvelopeList.tsx`).
- **Three switches in a row**: Budgets / Envelopes, then List / Flow / Treemap, then the currency.

### Own page (owner)

- Sidebar entry **Envelopes** next to Budgets (`components/layout/nav-items.ts`), path `/envelopes`, own header. `/budgets/envelopes` redirects, and `BudgetsTabs` goes away.
- The views become the tabs of the page. **proposed**: kept in the address (`?view=flow`).
- No backend change. Permissions stay `budgets:*`.

### Overview (owner: a donut)

A donut needs one scale and envelopes never convert, so there cannot be one donut for everything.

**proposed**:

- One small donut per currency, side by side, above the views and shared by all of them.
- Slices: what each envelope has in that currency, plus a grey slice for free money. A true whole: for the source accounts, assigned plus free is the balance.
- "Not covered" is money that does not exist, so it is a number next to the donut, not a slice. The same goes for held money that is not backed.
- The center shows the total in envelopes.
- A click picks the currency for the Flow view. This replaces the plates, the free note and the currency switch.
- Past about seven envelopes in one currency the smallest slices merge into "other".
- The dashboard has a pie to match (`ExpensesByCategoryCard.tsx`).

### Tiles (owner)

Each envelope is a tile with its accounts inside. The tiles replace the list; two layouts for the same thing are not kept.

**proposed**:

- A card with an envelope flap as its top edge, in the envelope's color. Not a literal envelope outline: amounts and bars do not fit inside one.
- The priority number on every tile, since a grid hides order more than a list does. Reorder by drag stays.
- Inside: the name, one thin bar per currency with `have / target`, "Short by …" when short, and the accounts as chips with the amount each gives (at most three, then "+2").
- One column on a phone.
- Closed envelopes in their own group at the bottom.

### Details modal (owner)

A click on a tile opens a modal (`ResponsiveDialog`, a sheet on a phone), replacing the row that opens in place.

- Now: targets with bars, sources with the amount taken and the cap, who took from its sources, edit, close and delete.
- **proposed**: the envelope's own small flow chart, which `focusEnvelope` in `lib/envelopes/flow.ts` already computes. The Flow view then needs no zoom, and the slow animation goes with it.
- With manual envelopes: the log of moves, "Put in" and "Take out".
- Later: statistics that need history.

### Flow and treemap (proposed)

- Flow stays as the second view, without zoom, with a short first-draw animation (about 250 ms, `cubicOut`).
- The treemap goes: tiles and a treemap are two tile views, and the donut shows the shares. If it stays, the account columns are flipped to read from the top (Q6).

## Part 2: the mechanic

### Manual envelopes (owner)

**proposed** model:

- An envelope has a **kind**: automatic or manual.
- A **move** has a date, an account, an amount above zero in the account's currency (whole minor units), a from, a to and a note. From and to are an envelope or the account's free money. So there are three moves: put in, take out, and envelope to envelope on the same account.
- A move is tied to one account, so its currency is exact and nothing is converted. Money between two accounts is a real transfer and stays a transaction; on the envelope side it is a take out on one account and a put in on the other.
- **Held** is the sum of the moves, per account, and never below zero: a take out above what the envelope holds in that account is refused.
- A target is optional. Without one the envelope is a pot that holds what was put in: the "envelope with no amount" the first plan left out.
- The log is the envelope's history, so a manual envelope has exact statistics from its first day.

Still open:

- **Spending** (Q3). An expense lowers the balance, but the envelope holds the same amount until the owner takes it out. Either that is logged by hand, or a transaction can say "paid from envelope X" and the move is made with it.
- **Putting in more than is free** (Q4). Refuse, or allow and show as not backed? A move with a past date is checked against today's balance either way.
- **Changing the kind** (Q5). Automatic to manual could write today's fill as the first moves. Manual to automatic could be refused while the envelope holds money.
- **Inactive and deleted accounts.** Today an inactive account gives nothing and a deleted one loses its source rows. What happens to money held in them?
- **Sources.** A manual envelope may need no source list: its accounts are the ones its moves name.

### Stacking (owner)

What "one" means is open (Q1).

**Reading A, assumed here: several envelopes on one account.** The balance of an account is a stack: envelopes take from it in priority order and the rest is free.

**proposed** rule: one priority list for both kinds, one fill function.

1. Free money of an account starts as its balance, or 0 when negative.
2. Take the open envelopes in priority order.
3. A manual envelope takes from each account the smaller of the free money and what it holds there. An automatic envelope takes as today.
4. What is left is unassigned.

Assigned plus unassigned is still the balance, for every account.

Example. Card has 1 000 EUR.

| # | Envelope | Kind | Wants from Card | Card at 1 000 | Card at 800 |
|---|---|---|---|---|---|
| 1 | Rent buffer | automatic | target 600 | 600 | 600 |
| 2 | Vacation | manual | holds 300 | 300 | 200 backed, 100 not backed |
| 3 | Laptop | automatic | target 900 | 100 | 0 |

When the balance drops, the lowest envelopes lose first. A manual envelope keeps what it holds on paper and shows the part that is not backed. Nothing is changed for the owner and nothing is blocked.

Should manual envelopes always come before automatic ones (Q2)? Logged money is a firmer promise than a computed mark, but one list is simpler and leaves the choice to the owner.

**Reading B: envelopes inside an envelope.** "Trip" holds "Flights" and "Hotel". The parent's target is the sum of the children's targets per currency, and the parent is one tile that opens. A separate feature (groups) that does not change the fill.

### Goals (owner: later, maybe)

**proposed**: a goal is an envelope with a target and an optional date, not a new thing (Q7).

- "Needed per month" is the shortfall divided by the months left, per target, in its currency. Whole minor units; the remainder goes to the last month.
- It needs only today's fill and the date, so it works for both kinds without history.
- Pace ("you save 120 a month") and a forecast ("complete in March") need history.

### History and statistics

| Statistic | Automatic | Manual |
|---|---|---|
| Taken per account, cap, shortfall, who took from its sources | now | now |
| Needed per month to a date | with the date | with the date |
| Fill over time, pace, forecast | needs stored history | from the log |

Two ways to get history for automatic envelopes (Q8):

- **Daily snapshot** of every fill. Exact, but starts empty on the day it ships.
- **Recompute** past days from the balance history with today's settings. Works for the past at once, but is wrong for any day before a change of targets, sources or priority.

**proposed**: snapshots, started early so the data exists when goals are built.

### Schema sketch (proposed, not final)

```sql
ALTER TABLE envelopes ADD COLUMN kind TEXT NOT NULL DEFAULT 'automatic';  -- or 'manual'
ALTER TABLE envelopes ADD COLUMN due_date TEXT;

CREATE TABLE envelope_moves (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    account_id INTEGER NOT NULL REFERENCES accounts(id),
    -- NULL: the free money of the account.
    from_envelope_id INTEGER REFERENCES envelopes(id),
    to_envelope_id INTEGER REFERENCES envelopes(id),
    -- Minor units of the account's currency.
    amount INTEGER NOT NULL CHECK (amount > 0),
    date TEXT NOT NULL,
    note TEXT,
    created_at TEXT,
    CHECK (from_envelope_id IS NOT NULL OR to_envelope_id IS NOT NULL)
) STRICT;
```

The envelope tables are in `0002_category_parent.sql`, which was in no release tag when [budget-spread.md](budget-spread.md) checked. Check again before choosing between a change to `0002` and a new migration.

Not looked at yet: what deleting an envelope or an account does to its moves, the API and MCP shape for moves, their permissions, and whether moves belong in Recent actions.

## Order of work (proposed)

Every step: failing test first, `docs/envelopes.md` updated with it.

1. **Decide** Q1 to Q4. The tiles and the modal depend on them.
2. **Page.** Own page, the donut overview, Flow without zoom, treemap removed. Independent of the mechanic.
3. **Tiles and modal** for automatic envelopes.
4. **Manual envelopes.** The fill function first (pure, table tests), then schema, service, API, MCP, UI, docs.
5. **Date on an envelope** and "needed per month".
6. **History** for automatic envelopes, then the statistics that need it.

## Open questions

1. **Stacking**: reading A (several envelopes on one account), reading B (envelopes inside an envelope), or both?
2. **Order in the stack**: one priority list for both kinds, or manual always first?
3. **Spending from a manual envelope**: by hand only, or a link from a transaction?
4. **Not backed money**: refuse a put in above the free money, or allow and warn?
5. **Changing the kind**: allowed, and what happens to the fill or the log?
6. **Treemap**: remove it, or keep it with the columns flipped? Was it the columns that looked reversed, not the tiles?
7. **Goals**: an envelope with a date, or something more, such as a plan to put a fixed amount aside every month?
8. **History** for automatic envelopes: snapshots or recompute? When to start?
9. **Accounts view**: with stacking, a view of one account and the envelopes on it may be worth more than the Flow view. Does it live on the Envelopes page or the Accounts page?
