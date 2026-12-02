package mcpserver

const (
	amountDoc = "Exact decimal as a string, for example \"12.50\". Never a float."
	spaceDoc  = "Id of the space, from list_spaces."
)

// txPaymentArgs is money that moves on one account.
type txPaymentArgs struct {
	AccountID int64  `json:"account_id" jsonschema:"Account id, from list_accounts (not a debt)."`
	Amount    string `json:"amount" jsonschema:"Signed decimal string, account currency: negative leaves, positive enters."`
}

// txLineArgs is an amount for a category.
type txLineArgs struct {
	CategoryID int64  `json:"category_id,omitempty" jsonschema:"Category id, from list_categories; its type fits the transaction. Omit for none."`
	CurrencyID int64  `json:"currency_id,omitempty" jsonschema:"Currency id, one of the payment accounts' currencies; optional when they share one."`
	Amount     string `json:"amount" jsonschema:"Positive decimal string in the line's currency."`
	Note       string `json:"note,omitempty" jsonschema:"What it was for, for example bus."`
}

// txFields is what a new transaction is made of.
type txFields struct {
	Type        string          `json:"type" jsonschema:"income, expense or transfer (between two accounts of this space)."`
	Description string          `json:"description,omitempty"`
	Date        string          `json:"date,omitempty" jsonschema:"YYYY-MM-DD. Defaults to today."`
	Payments    []txPaymentArgs `json:"payments" jsonschema:"The money that moved, one payment per account, signed (see the tool description)."`
	Lines       []txLineArgs    `json:"lines,omitempty" jsonschema:"What it was for: required for an income or expense, optional fee lines for a transfer."`
	TagIDs      []int64         `json:"tag_ids,omitempty" jsonschema:"Tag ids, from list_tags."`
	// The key makes a retry safe: a second create with it fails and names the first transaction.
	ExternalID string `json:"external_id,omitempty" jsonschema:"Your own key, e.g. a receipt number. A repeat fails naming the first one: retries are safe."`
}

// similarItemArgs is what a bank line or receipt says about a transaction.
type similarItemArgs struct {
	Key         string `json:"key,omitempty" jsonschema:"Your label for the item, echoed back, e.g. the line number."`
	ExternalID  string `json:"external_id,omitempty" jsonschema:"Its receipt number or other key: finds it under any source, whatever its amount."`
	Date        string `json:"date,omitempty" jsonschema:"YYYY-MM-DD. With amount, finds transactions of about this day."`
	Amount      string `json:"amount,omitempty" jsonschema:"Exact decimal string, sign ignored, in the currency below."`
	Currency    string `json:"currency,omitempty" jsonschema:"Currency code of the amount, e.g. EUR. Not needed with account_id."`
	AccountID   int64  `json:"account_id,omitempty" jsonschema:"Only transactions paid from this account; its currency is the amount's."`
	Description string `json:"description,omitempty" jsonschema:"Text on the line; an equal description ranks a match higher."`
}

type findSimilarArgs struct {
	SpaceID           int64             `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	Items             []similarItemArgs `json:"items" jsonschema:"1 to 500 items to look for."`
	DateToleranceDays *int              `json:"date_tolerance_days,omitempty" jsonschema:"Days either side of the date that still count (default 1, at most 31)."`
	MaxPerItem        int               `json:"max_per_item,omitempty" jsonschema:"Most matches per item (default 5, at most 50)."`
}

type createTxArgs struct {
	SpaceID int64 `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	txFields
}

type createTxsArgs struct {
	SpaceID      int64      `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	Transactions []txFields `json:"transactions" jsonschema:"1 to 500 transactions, each as for create_transaction."`
}

type updateTxArgs struct {
	SpaceID     int64           `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID          int64           `json:"id" jsonschema:"Id of the transaction."`
	Type        string          `json:"type,omitempty" jsonschema:"income, expense or transfer."`
	Description *string         `json:"description,omitempty"`
	Date        string          `json:"date,omitempty" jsonschema:"YYYY-MM-DD."`
	Payments    []txPaymentArgs `json:"payments,omitempty" jsonschema:"Replaces all payments: send every one, not only those that change."`
	Lines       []txLineArgs    `json:"lines,omitempty" jsonschema:"Replaces all lines: send every one."`
	TagIDs      []int64         `json:"tag_ids,omitempty" jsonschema:"Replaces the tags."`
}

// txPatch is one change in update_transactions: the id and what changes.
type txPatch struct {
	ID          int64           `json:"id" jsonschema:"Id of the transaction."`
	Type        string          `json:"type,omitempty" jsonschema:"income, expense or transfer."`
	Description *string         `json:"description,omitempty"`
	Date        string          `json:"date,omitempty" jsonschema:"YYYY-MM-DD."`
	Payments    []txPaymentArgs `json:"payments,omitempty" jsonschema:"Replaces all payments: send every one, not only those that change."`
	Lines       []txLineArgs    `json:"lines,omitempty" jsonschema:"Replaces all lines: send every one."`
	TagIDs      []int64         `json:"tag_ids,omitempty" jsonschema:"Replaces the tags."`
}

type updateTxsArgs struct {
	SpaceID      int64     `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	Transactions []txPatch `json:"transactions" jsonschema:"1 to 500 changes, each as for update_transaction plus the transaction's id."`
}

type createAccountArgs struct {
	SpaceID        int64  `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	Name           string `json:"name"`
	Type           string `json:"type,omitempty" jsonschema:"bank, cash or crypto (default cash)."`
	CurrencyID     int64  `json:"currency_id,omitempty" jsonschema:"Currency id (list_currencies) or currency_code."`
	CurrencyCode   string `json:"currency_code,omitempty" jsonschema:"Currency code such as EUR, added if missing."`
	InitialBalance string `json:"initial_balance,omitempty" jsonschema:"Exact decimal as a string."`
	IsActive       *bool  `json:"is_active,omitempty"`
}

type updateAccountArgs struct {
	SpaceID        int64   `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID             int64   `json:"id" jsonschema:"Id of the account."`
	Name           *string `json:"name,omitempty"`
	Type           *string `json:"type,omitempty" jsonschema:"bank, cash or crypto."`
	CurrencyID     int64   `json:"currency_id,omitempty"`
	CurrencyCode   string  `json:"currency_code,omitempty"`
	InitialBalance string  `json:"initial_balance,omitempty" jsonschema:"Exact decimal as a string."`
	IsActive       *bool   `json:"is_active,omitempty"`
}

type createCategoryArgs struct {
	SpaceID int64  `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	Name    string `json:"name"`
	Type    string `json:"type" jsonschema:"expense or income."`
	Icon    string `json:"icon,omitempty"`
	Color   string `json:"color,omitempty" jsonschema:"Hex color such as #3b82f6."`
}

type updateCategoryArgs struct {
	SpaceID int64   `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID      int64   `json:"id" jsonschema:"Id of the category."`
	Name    *string `json:"name,omitempty"`
	Icon    *string `json:"icon,omitempty"`
	Color   *string `json:"color,omitempty"`
}

type tagArgs struct {
	SpaceID int64  `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	Name    string `json:"name"`
}

type renameTagArgs struct {
	SpaceID int64  `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID      int64  `json:"id" jsonschema:"Id of the tag."`
	Name    string `json:"name"`
}

type createCurrencyArgs struct {
	SpaceID  int64  `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	Code     string `json:"code" jsonschema:"Currency code such as EUR or BTC."`
	Name     string `json:"name,omitempty"`
	Symbol   string `json:"symbol,omitempty"`
	Decimals *int   `json:"decimals,omitempty" jsonschema:"Digits after the decimal point (default 2, JPY 0)."`
	Rate     string `json:"rate,omitempty" jsonschema:"Value of one unit in the base currency. Exact decimal string."`
}

type updateCurrencyArgs struct {
	SpaceID  int64   `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID       int64   `json:"id" jsonschema:"Id of the currency."`
	Name     *string `json:"name,omitempty"`
	Symbol   *string `json:"symbol,omitempty"`
	Decimals *int    `json:"decimals,omitempty"`
	Rate     string  `json:"rate,omitempty" jsonschema:"Value of one unit in the base currency. Exact decimal string."`
}

type budgetFields struct {
	Name            *string `json:"name,omitempty"`
	Amount          string  `json:"amount,omitempty" jsonschema:"Limit per period, in currency_id. Exact decimal string."`
	CurrencyID      int64   `json:"currency_id,omitempty" jsonschema:"Currency id, from list_currencies."`
	Period          string  `json:"period,omitempty" jsonschema:"weekly, monthly, yearly or custom (needs both dates)."`
	StartDate       string  `json:"start_date,omitempty" jsonschema:"YYYY-MM-DD, custom period."`
	EndDate         string  `json:"end_date,omitempty" jsonschema:"YYYY-MM-DD, custom period."`
	IsGlobal        *bool   `json:"is_global,omitempty" jsonschema:"Count every expense, ignoring categories and tags."`
	NotifyAtPercent *int    `json:"notify_at_percent,omitempty"`
	IsActive        *bool   `json:"is_active,omitempty"`
	CategoryIDs     []int64 `json:"category_ids,omitempty"`
	TagIDs          []int64 `json:"tag_ids,omitempty"`
}

type createBudgetArgs struct {
	SpaceID int64 `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	budgetFields
}

type updateBudgetArgs struct {
	SpaceID int64 `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID      int64 `json:"id" jsonschema:"Id of the budget."`
	budgetFields
}

type envelopeTargetArg struct {
	CurrencyID int64  `json:"currency_id" jsonschema:"Currency id, from list_currencies."`
	Amount     string `json:"amount" jsonschema:"Exact decimal string, positive, with no more decimals than the currency."`
}

type envelopeSourceArg struct {
	AccountID int64   `json:"account_id" jsonschema:"A bank, cash or crypto account in one of the target currencies."`
	Cap       *string `json:"cap,omitempty" jsonschema:"At most this much from the account, exact decimal string."`
}

type envelopeFields struct {
	Name    *string             `json:"name,omitempty"`
	Targets []envelopeTargetArg `json:"targets,omitempty" jsonschema:"One per currency. Replaces the stored ones."`
	Sources []envelopeSourceArg `json:"sources,omitempty" jsonschema:"Accounts in the order tried; each target needs one in its currency."`
	Closed  *bool               `json:"closed,omitempty" jsonschema:"A closed envelope takes nothing."`
}

type createEnvelopeArgs struct {
	SpaceID int64 `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	envelopeFields
}

type updateEnvelopeArgs struct {
	SpaceID int64 `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID      int64 `json:"id" jsonschema:"Id of the envelope."`
	envelopeFields
}

type reorderEnvelopesArgs struct {
	SpaceID int64   `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	IDs     []int64 `json:"ids" jsonschema:"Every envelope id, highest priority first."`
}

type createCreditCardArgs struct {
	SpaceID        int64  `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	AccountID      int64  `json:"account_id,omitempty" jsonschema:"A bank account to turn into a card; then only the terms are used."`
	Name           string `json:"name,omitempty"`
	CurrencyID     int64  `json:"currency_id,omitempty" jsonschema:"Currency id (list_currencies) or currency_code."`
	CurrencyCode   string `json:"currency_code,omitempty" jsonschema:"Currency code such as EUR, added if missing."`
	InitialBalance string `json:"initial_balance,omitempty" jsonschema:"Exact decimal as a string, negative when money is already owed."`
	IsActive       *bool  `json:"is_active,omitempty"`
	Limit          string `json:"limit" jsonschema:"Credit limit, exact decimal as a string, in the account currency."`
	StatementDay   int    `json:"statement_day" jsonschema:"Day of the month the billing period closes (1-31; a shorter month uses its last day)."`
	GraceDays      int    `json:"grace_days,omitempty" jsonschema:"Days from the statement to the payment due date (0-60)."`
}

type updateCreditCardArgs struct {
	SpaceID        int64   `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID             int64   `json:"id" jsonschema:"Id of the credit card."`
	Name           *string `json:"name,omitempty"`
	InitialBalance string  `json:"initial_balance,omitempty" jsonschema:"Exact decimal as a string."`
	IsActive       *bool   `json:"is_active,omitempty"`
	Limit          string  `json:"limit,omitempty" jsonschema:"Exact decimal as a string."`
	StatementDay   *int    `json:"statement_day,omitempty"`
	GraceDays      *int    `json:"grace_days,omitempty"`
}

type createDebtArgs struct {
	SpaceID      int64  `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	Name         string `json:"name"`
	DebtType     string `json:"debt_type" jsonschema:"i_owe (I borrowed) or owed_to_me (I lent)."`
	CurrencyID   int64  `json:"currency_id" jsonschema:"Currency id, from list_currencies."`
	Amount       string `json:"amount" jsonschema:"Total amount. Exact decimal as a string."`
	Origin       string `json:"origin,omitempty" jsonschema:"new (money moves now) or existing (already happened)."`
	AccountID    int64  `json:"account_id,omitempty" jsonschema:"With origin new: the account the money went from or to."`
	Date         string `json:"date,omitempty" jsonschema:"YYYY-MM-DD."`
	DueDate      string `json:"due_date,omitempty" jsonschema:"YYYY-MM-DD."`
	Counterparty string `json:"counterparty,omitempty"`
	Description  string `json:"description,omitempty"`
}

type updateDebtArgs struct {
	SpaceID      int64   `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID           int64   `json:"id" jsonschema:"Id of the debt."`
	Name         *string `json:"name,omitempty"`
	DebtType     *string `json:"debt_type,omitempty"`
	CurrencyID   int64   `json:"currency_id,omitempty"`
	Amount       string  `json:"amount,omitempty" jsonschema:"Exact decimal as a string."`
	DueDate      *string `json:"due_date,omitempty"`
	Counterparty *string `json:"counterparty,omitempty"`
	Description  *string `json:"description,omitempty"`
}

type debtPaymentArgs struct {
	SpaceID     int64  `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID          int64  `json:"id" jsonschema:"Id of the debt."`
	AccountID   int64  `json:"account_id" jsonschema:"The account the money moves through."`
	Amount      string `json:"amount" jsonschema:"Exact decimal as a string."`
	Date        string `json:"date,omitempty" jsonschema:"YYYY-MM-DD."`
	Description string `json:"description,omitempty"`
}

type createRuleArgs struct {
	SpaceID        int64            `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	Name           string           `json:"name"`
	Description    string           `json:"description,omitempty"`
	TriggerType    string           `json:"trigger_type" jsonschema:"on_transaction_create or on_transaction_update."`
	Priority       int              `json:"priority,omitempty" jsonschema:"Lower runs first."`
	Conditions     map[string]any   `json:"conditions" jsonschema:"When the rule applies (see the tool description)."`
	Actions        []map[string]any `json:"actions" jsonschema:"What the rule does (see the tool description)."`
	IsActive       *bool            `json:"is_active,omitempty"`
	StopProcessing *bool            `json:"stop_processing,omitempty" jsonschema:"Skip later rules after a match."`
}

type updateRuleArgs struct {
	SpaceID        int64            `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID             int64            `json:"id" jsonschema:"Id of the rule."`
	Name           string           `json:"name,omitempty"`
	Description    *string          `json:"description,omitempty"`
	TriggerType    string           `json:"trigger_type,omitempty"`
	Priority       *int             `json:"priority,omitempty"`
	Conditions     map[string]any   `json:"conditions,omitempty" jsonschema:"Replaces all conditions (see create rule)."`
	Actions        []map[string]any `json:"actions,omitempty" jsonschema:"Replaces all actions (see create rule)."`
	IsActive       *bool            `json:"is_active,omitempty"`
	StopProcessing *bool            `json:"stop_processing,omitempty"`
}

type testRuleArgs struct {
	SpaceID       int64 `json:"space_id" jsonschema:"Id of the space, from list_spaces."`
	ID            int64 `json:"id" jsonschema:"Id of the rule."`
	TransactionID int64 `json:"transaction_id" jsonschema:"The transaction to try the rule on."`
}
