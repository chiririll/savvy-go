package filter

import (
	"context"
	"strings"

	"github.com/shopspring/decimal"

	"savvy-go/internal/db/sqlc"
	"savvy-go/internal/store"
)

// TxFilter selects and orders transactions. Zero values leave filters unset.
type TxFilter struct {
	Type                 string
	AccountID            int64
	AccountIDs           []int64
	Currencies           []string // codes; a transfer matches when either side is one
	CategoryID           int64
	CategoryIDs          []int64
	ReportCategoryIDs    []int64 // exact; intersects the other category filters on a single line
	FromAccountID        int64
	ToAccountID          int64
	IncludeSubcategories bool
	Uncategorised        bool
	IncludeTransferFees  bool
	TagIDs               []int64
	Status               string
	Days                 TxDays
	External             TxExternalKey
	Sort                 TxSort
	// Search is free text: space-separated terms, all of which must match
	// (see searchWhere).
	Search string
}

// TxDays filters by inclusive bounds, exact dates, or both.
type TxDays struct {
	Start string
	End   string
	Dates []string // only these days (YYYY-MM-DD)
}

// TxExternalKey finds a caller's transaction by ID, under any source if Source is empty.
type TxExternalKey struct {
	ID     string
	Source string
}

// TxSort orders the list without changing which transactions match.
type TxSort struct {
	By  string
	Dir string
}

func (f TxFilter) includesTransferFees() bool {
	return f.Type == "expense" && f.IncludeTransferFees
}

// FiltersTransferFeeLines reports whether totals should use only the fee lines
// matching the category selection, rather than all fees on matching transfers.
func (f TxFilter) FiltersTransferFeeLines() bool {
	return len(f.ReportCategoryIDs) > 0 || (f.includesTransferFees() &&
		(f.CategoryID > 0 || len(f.CategoryIDs) > 0 || f.Uncategorised))
}

const txLineQuery = `SELECT 1 FROM transaction_lines l WHERE l.transaction_id = t.id`

func txTypeWhere(f TxFilter) (string, []any) {
	if !f.includesTransferFees() {
		if f.Type == "" {
			return "", nil
		}
		return ` AND t.type = ?`, []any{f.Type}
	}
	q := ` AND (t.type = 'expense' OR (t.type = 'transfer' AND EXISTS (` + txLineQuery
	// Report categories already require the intersection for every type in txCategoryWhere.
	if len(f.ReportCategoryIDs) == 0 {
		if line, args := txCategoryIntersection(f); line != "" {
			return q + ` AND ` + line + `)))`, args
		}
	}
	return q + `)))`, nil
}

func txAccountWhere(f TxFilter) (string, []any) {
	var q string
	var args []any
	if f.AccountID > 0 {
		q += ` AND EXISTS (SELECT 1 FROM payments p WHERE p.transaction_id = t.id AND p.account_id = ?)`
		args = append(args, f.AccountID)
	}
	if f.FromAccountID > 0 {
		q += ` AND EXISTS (SELECT 1 FROM payments p WHERE p.transaction_id = t.id AND p.account_id = ? AND p.amount < 0)`
		args = append(args, f.FromAccountID)
	}
	if f.ToAccountID > 0 {
		q += ` AND EXISTS (SELECT 1 FROM payments p WHERE p.transaction_id = t.id AND p.account_id = ? AND p.amount > 0)`
		args = append(args, f.ToAccountID)
	}
	if len(f.AccountIDs) > 0 {
		q += ` AND EXISTS (SELECT 1 FROM payments p WHERE p.transaction_id = t.id AND p.account_id IN (` +
			Placeholders(len(f.AccountIDs)) + `))`
		for _, id := range f.AccountIDs {
			args = append(args, id)
		}
	}
	if len(f.Currencies) > 0 {
		ph := Placeholders(len(f.Currencies))
		// currencies.code compares without regard to case. A transaction is
		// in a currency when it moved money in it or has a line in it.
		q += ` AND (EXISTS (SELECT 1 FROM payments p
				JOIN accounts a ON a.id = p.account_id
				JOIN currencies c ON c.id = a.currency_id
				WHERE p.transaction_id = t.id AND c.code IN (` + ph + `))
			OR EXISTS (SELECT 1 FROM transaction_lines l
				JOIN currencies c ON c.id = l.currency_id
				WHERE l.transaction_id = t.id AND c.code IN (` + ph + `)))`
		for range 2 {
			for _, code := range f.Currencies {
				args = append(args, code)
			}
		}
	}
	return q, args
}

func txCategoryWhere(f TxFilter) (string, []any) {
	const lineExists = ` AND EXISTS (` + txLineQuery + ` AND `
	if len(f.ReportCategoryIDs) > 0 {
		line, args := txCategoryIntersection(f)
		return lineExists + line + `)`, args
	}
	var q string
	var args []any
	if f.CategoryID > 0 {
		q += lineExists + `l.category_id = ?)`
		args = append(args, f.CategoryID)
	}
	if len(f.CategoryIDs) > 0 {
		line, lineArgs := txCategoryLine(f)
		q += lineExists + line + `)`
		args = append(args, lineArgs...)
	}
	if f.Uncategorised {
		q += lineExists + `l.category_id IS NULL)`
	}
	return q, args
}

func txWhere(f TxFilter) (string, []any) {
	q := `WHERE 1=1`
	var args []any
	add := func(clause string, values []any) {
		q += clause
		args = append(args, values...)
	}
	add(txTypeWhere(f))
	add(txAccountWhere(f))
	add(txCategoryWhere(f))
	if len(f.TagIDs) > 0 {
		q += ` AND EXISTS (SELECT 1 FROM transaction_tag tt WHERE tt.transaction_id = t.id AND tt.tag_id IN (` + Placeholders(
			len(f.TagIDs),
		) + `))`
		for _, id := range f.TagIDs {
			args = append(args, id)
		}
	}
	if f.Status != "" {
		q += ` AND t.status = ?`
		args = append(args, f.Status)
	}
	if f.External.ID != "" {
		q += ` AND t.external_id = ?`
		args = append(args, f.External.ID)
		if f.External.Source != "" {
			q += ` AND t.external_source = ?`
			args = append(args, f.External.Source)
		}
	}
	if f.Days.Start != "" {
		q += ` AND (t.date IS NULL OR t.date >= ?)`
		args = append(args, f.Days.Start)
	}
	if f.Days.End != "" {
		q += ` AND (t.date IS NULL OR t.date <= ?)`
		args = append(args, f.Days.End)
	}
	if len(f.Days.Dates) > 0 {
		q += ` AND t.date IN (` + Placeholders(len(f.Days.Dates)) + `)`
		for _, d := range f.Days.Dates {
			args = append(args, d)
		}
	}
	sq, sargs := searchWhere(f.Search)
	return q + sq, append(args, sargs...)
}

// txCategoryLine matches the clicked category list and optionally its direct children.
func txCategoryLine(f TxFilter) (string, []any) {
	ph := Placeholders(len(f.CategoryIDs))
	q := `(l.category_id IN (` + ph + `)`
	var args []any
	for _, id := range f.CategoryIDs {
		args = append(args, id)
	}
	if f.IncludeSubcategories {
		q += ` OR l.category_id IN (SELECT cat.id FROM categories cat WHERE cat.parent_id IN (` + ph + `))`
		for _, id := range f.CategoryIDs {
			args = append(args, id)
		}
	}
	return q + `)`, args
}

// txCategoryIntersection applies every category filter to the same line l.
func txCategoryIntersection(f TxFilter) (string, []any) {
	var parts []string
	var args []any
	if len(f.ReportCategoryIDs) > 0 {
		parts = append(parts, `l.category_id IN (`+Placeholders(len(f.ReportCategoryIDs))+`)`)
		for _, id := range f.ReportCategoryIDs {
			args = append(args, id)
		}
	}
	if f.CategoryID > 0 {
		parts = append(parts, `l.category_id = ?`)
		args = append(args, f.CategoryID)
	}
	if len(f.CategoryIDs) > 0 {
		line, lineArgs := txCategoryLine(f)
		parts = append(parts, line)
		args = append(args, lineArgs...)
	}
	if f.Uncategorised {
		parts = append(parts, `l.category_id IS NULL`)
	}
	return strings.Join(parts, ` AND `), args
}

// txSize is how much money a transaction moved, in the base currency: the
// larger of what came in and what went out, so a transfer counts once and a
// transfer fee is not added to it.
const txSize = `(SELECT MAX(
		COALESCE(SUM(CASE WHEN p.amount > 0 THEN p.amount * COALESCE(NULLIF(CAST(c.rate AS REAL), 0), 1) / pow(10, c.decimals) END), 0),
		COALESCE(-SUM(CASE WHEN p.amount < 0 THEN p.amount * COALESCE(NULLIF(CAST(c.rate AS REAL), 0), 1) / pow(10, c.decimals) END), 0))
	FROM payments p
	JOIN accounts a ON a.id = p.account_id
	JOIN currencies c ON c.id = a.currency_id
	WHERE p.transaction_id = t.id)`

// txOrderBy maps whitelisted sort keys to SQL; request strings never reach the query.
func txOrderBy(sort TxSort) string {
	dir := "DESC"
	if sort.Dir == "asc" {
		dir = "ASC"
	}
	switch sort.By {
	case "amount":
		return txSize + ` ` + dir + `, t.id ` + dir
	case "created_at":
		return `t.created_at ` + dir + `, t.id ` + dir
	default:
		// Undated last in both directions, in the shape of the indexes in
		// migrate/sql/space/0001_base: DESC puts NULL last by itself, ASC needs the
		// (date IS NULL) key first.
		if dir == "DESC" {
			return `t.date DESC NULLS LAST, COALESCE(t.day_order, t.id) DESC, t.id DESC`
		}
		return `(t.date IS NULL), t.date ASC, COALESCE(t.day_order, t.id) ASC, t.id ASC`
	}
}

func CountTransactions(ctx context.Context, sqlDB store.DB, f TxFilter) (int64, error) {
	where, args := txWhere(f)
	var n int64
	err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions t `+where, args...).Scan(&n)
	return n, err
}

// SummaryRow is one income or expense with what folds it into the base currency.
type SummaryRow struct {
	Type     string
	Minor    int64
	Decimals int64
	Rate     decimal.Decimal
	IsBase   bool
}

// SummaryRows lists the lines of the income and expenses in a status that
// match f. The Status of f is replaced by status, since a summary covers one
// status; a Type of f still narrows it. Transfer fees are expenses only in
// the opt-in expense view. Lines, never payments: change is not income.
func SummaryRows(ctx context.Context, sqlDB store.DB, f TxFilter, status string) ([]SummaryRow, error) {
	f.Status = status
	where, args := txWhere(f)
	kind := `t.type`
	if f.includesTransferFees() {
		kind = `'expense'`
		if line, lineArgs := txCategoryIntersection(f); line != "" {
			where += ` AND (t.type <> 'transfer' OR (` + line + `))`
			args = append(args, lineArgs...)
		}
	} else {
		where += ` AND t.type IN ('income', 'expense')`
	}
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT `+kind+`, l.amount, c.rate, c.is_base, c.decimals
		FROM transactions t
		JOIN transaction_lines l ON l.transaction_id = t.id
		JOIN currencies c ON c.id = l.currency_id
		`+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SummaryRow{}
	for rows.Next() {
		var r SummaryRow
		var isBase int64
		if err := rows.Scan(&r.Type, &r.Minor, &r.Rate, &isBase, &r.Decimals); err != nil {
			return nil, err
		}
		r.IsBase = isBase != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func ListTransactions(
	ctx context.Context,
	sqlDB store.DB,
	f TxFilter,
	limit, offset int,
) ([]sqlc.GetTransactionRow, error) {
	where, args := txWhere(f)
	args = append(args, limit, offset)
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT t.id, t.type, t.status, t.description, t.date, t.day_order, t.external_source, t.external_id, t.created_by,
			t.created_at, t.updated_at
		FROM transactions t
		`+where+`
		ORDER BY `+txOrderBy(f.Sort)+`
		LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []sqlc.GetTransactionRow{}
	for rows.Next() {
		var r sqlc.GetTransactionRow
		if err := rows.Scan(&r.ID, &r.Type, &r.Status, &r.Description, &r.Date, &r.DayOrder, &r.ExternalSource, &r.ExternalID,
			&r.CreatedBy, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
