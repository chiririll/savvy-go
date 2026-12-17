package reports

import (
	"context"
	"strings"

	"github.com/shopspring/decimal"

	"savvy-go/internal/db/filter"
	"savvy-go/internal/money"
	"savvy-go/internal/store"
)

// BudgetAmount is a budget limit in the budget's own currency. Rate is that
// currency's rate to the base currency, for callers that fold budgets together.
type BudgetAmount struct {
	Amount money.Money
	Rate   decimal.Decimal
	IsBase bool
}

func ScopedMonthlyBudgets(ctx context.Context, sqlDB store.DB, categoryIDs, tagIDs []int64) []BudgetAmount {
	q := `SELECT b.amount, c.rate, c.is_base, c.id, c.decimals FROM budgets b
		JOIN currencies c ON c.id = b.currency_id
		WHERE b.is_active = 1 AND b.period = 'monthly' AND b.is_global = 0 AND (`
	var args []any
	parts := []string{}
	if len(categoryIDs) > 0 {
		parts = append(
			parts,
			`EXISTS (SELECT 1 FROM budget_category bc WHERE bc.budget_id = b.id AND bc.category_id IN (`+filter.Placeholders(
				len(categoryIDs),
			)+`))`,
		)
		for _, id := range categoryIDs {
			args = append(args, id)
		}
	}
	if len(tagIDs) > 0 {
		parts = append(
			parts,
			`EXISTS (SELECT 1 FROM budget_tag bt WHERE bt.budget_id = b.id AND bt.tag_id IN (`+filter.Placeholders(len(tagIDs))+`))`,
		)
		for _, id := range tagIDs {
			args = append(args, id)
		}
	}
	q += strings.Join(parts, " OR ") + `)`
	return scanBudgetAmounts(ctx, sqlDB, q, args)
}

func scanBudgetAmounts(ctx context.Context, sqlDB store.DB, q string, args []any) []BudgetAmount {
	rows, err := sqlDB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []BudgetAmount
	for rows.Next() {
		var minor, base, currencyID, decimals int64
		var rate decimal.Decimal
		if err := rows.Scan(&minor, &rate, &base, &currencyID, &decimals); err != nil {
			return nil
		}
		unit := money.Unit{ID: currencyID, Decimals: int(decimals)}
		out = append(out, BudgetAmount{Amount: money.New(minor, unit), Rate: rate, IsBase: base != 0})
	}
	return out
}

// BudgetSpent sums what the lines of confirmed expenses in [start,end] add up
// to (a transfer fee is one), optionally scoped by category/tag IN lists,
// expressed in the currency `in` whose rate to the base currency is inRate (1
// when it is the base). Variable-length IN cannot be a single sqlc query.
func BudgetSpent(
	ctx context.Context,
	sqlDB store.DB,
	start, end string,
	categoryIDs, tagIDs []int64,
	in money.Unit,
	inRate decimal.Decimal,
) (money.Money, error) {
	zero := money.Zero(in)
	q := `
		SELECT COALESCE(SUM(l.amount), 0), c.decimals, c.rate
		` + lineFrom + `
		WHERE t.status = 'confirmed' AND ` + lineKind + ` = 'expense'
			AND t.date >= ? AND t.date <= ?`
	args := []any{start, end}
	if categoryIDs != nil {
		if len(categoryIDs) == 0 {
			return zero, nil
		}
		q += ` AND l.category_id IN (` + filter.Placeholders(len(categoryIDs)) + `)`
		for _, id := range categoryIDs {
			args = append(args, id)
		}
	}
	if len(tagIDs) > 0 {
		q += ` AND EXISTS (
			SELECT 1 FROM transaction_tag tt
			WHERE tt.transaction_id = t.id AND tt.tag_id IN (` + filter.Placeholders(len(tagIDs)) + `))`
		for _, id := range tagIDs {
			args = append(args, id)
		}
	}
	q += ` GROUP BY c.id`
	rows, err := sqlDB.QueryContext(ctx, q, args...)
	if err != nil {
		return zero, err
	}
	defer rows.Close()
	total := decimal.Zero
	for rows.Next() {
		var minor, decimals int64
		var rate decimal.Decimal
		if err := rows.Scan(&minor, &decimals, &rate); err != nil {
			return zero, err
		}
		total = total.Add(toBase(minor, decimals, rate))
	}
	if err := rows.Err(); err != nil {
		return zero, err
	}
	return money.FromDecimal(total.DivRound(inRate, money.RateDivPrecision), in), nil
}
