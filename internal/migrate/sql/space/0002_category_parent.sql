-- Groups a category under another of the same type, one level deep.
-- internal/ledger checks the type and depth; a parent's deletion frees its children.
ALTER TABLE categories ADD COLUMN parent_id INTEGER REFERENCES categories(id) ON DELETE SET NULL;

-- Envelopes mark account money for a purpose. The fill is computed from the
-- balances (internal/ledger), so only the definition is stored.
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
CREATE INDEX IF NOT EXISTS envelope_targets_currency_idx ON envelope_targets (currency_id);

CREATE TABLE envelope_sources (
    envelope_id INTEGER NOT NULL REFERENCES envelopes(id) ON DELETE CASCADE,
    account_id INTEGER NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    -- In the account's currency. NULL: as much as the target needs.
    cap INTEGER CHECK (cap IS NULL OR cap > 0),
    PRIMARY KEY (envelope_id, account_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS envelope_sources_account_idx ON envelope_sources (account_id);
