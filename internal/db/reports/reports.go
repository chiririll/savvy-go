// Package reports contains the database queries for reports and budget spending.
package reports

import (
	"github.com/shopspring/decimal"

	"savvy-go/internal/db/filter"
)

// The aggregates below fold amounts of several currencies into one currency.
// Each row is converted at its currency's rate and the converted values are
// added unrounded, so a total rounds once, into a money.Money, instead of once
// per currency group.

// major is minor units of a currency with the given decimals in major units.
func major(minor, decimals int64) decimal.Decimal {
	return decimal.New(minor, -int32(decimals))
}

// toBase converts minor units of a currency (given its decimals and rate to
// the base currency) into base-currency major units.
func toBase(minor, decimals int64, rate decimal.Decimal) decimal.Decimal {
	return major(minor, decimals).Mul(rate)
}

// A report reads lines, never payments: the money that moved says nothing
// about what it was for, so change is not income and a transfer fee is
// spending. Every line is in its own currency, and is converted at that
// currency's rate, not the account's.
const lineFrom = `FROM transaction_lines l
		JOIN transactions t ON t.id = l.transaction_id
		JOIN currencies c ON c.id = l.currency_id
		LEFT JOIN categories cat ON cat.id = l.category_id`

// For income and expenses, lineKind follows the category if present. Fees on
// local transfers are source expenses. Debt and cross-space mirrors do not
// contribute report lines.
const lineKind = `CASE
	WHEN t.type IN ('income', 'expense') THEN COALESCE(cat.type, t.type)
	WHEN t.type = 'transfer' THEN 'expense'
END`

// ReportWhere is the shared report/budget aggregation filter. AccountIDs match
// a transaction with a payment on one of the accounts.
type ReportWhere struct {
	Type        string
	Start       string
	End         string
	CategoryID  int64
	AccountIDs  []int64
	CategoryIDs []int64
	TagIDs      []int64
}

// Clause builds `WHERE …` plus args for the lines of confirmed transactions in
// a range, over lineFrom.
func Clause(w ReportWhere) (string, []any) {
	q := `WHERE t.status = 'confirmed' AND ` + lineKind + ` = ? AND t.date >= ? AND t.date <= ?`
	args := []any{w.Type, w.Start, w.End}
	if w.CategoryID > 0 {
		q += ` AND l.category_id = ?`
		args = append(args, w.CategoryID)
	}
	if len(w.CategoryIDs) > 0 {
		q += ` AND l.category_id IN (` + filter.Placeholders(len(w.CategoryIDs)) + `)`
		for _, id := range w.CategoryIDs {
			args = append(args, id)
		}
	}
	return reportAccountTags(q, args, w)
}

func reportAccountTags(q string, args []any, w ReportWhere) (string, []any) {
	if len(w.AccountIDs) > 0 {
		q += ` AND EXISTS (SELECT 1 FROM payments p WHERE p.transaction_id = t.id AND p.account_id IN (` +
			filter.Placeholders(len(w.AccountIDs)) + `))`
		for _, id := range w.AccountIDs {
			args = append(args, id)
		}
	}
	if len(w.TagIDs) > 0 {
		q += ` AND EXISTS (SELECT 1 FROM transaction_tag tt WHERE tt.transaction_id = t.id AND tt.tag_id IN (` + filter.Placeholders(
			len(w.TagIDs),
		) + `))`
		for _, id := range w.TagIDs {
			args = append(args, id)
		}
	}
	return q, args
}
