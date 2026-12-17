package reports

import (
	"context"

	"github.com/shopspring/decimal"

	"savvy-go/internal/money"
	"savvy-go/internal/store"
)

// PeriodExpr is the SQLite date grouping expression for report series.
func PeriodExpr(groupBy string) string {
	switch groupBy {
	case "week":
		return `DATE(t.date, '-' || strftime('%w', t.date) || ' days')`
	case "month":
		return `DATE(t.date, 'start of month')`
	default:
		return `DATE(t.date)`
	}
}

type DayTotal struct {
	Day   string
	Total money.Money
	Count int
}

// DailyTotals is the total and the number of transactions per day in the base
// currency. A transaction counts once however many lines or currencies it has,
// so the count is a query of its own.
func DailyTotals(ctx context.Context, sqlDB store.DB, w ReportWhere, base money.Unit) []DayTotal {
	where, args := Clause(w)
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT DATE(t.date), SUM(l.amount), c.decimals, c.rate
		`+lineFrom+`
		`+where+` GROUP BY DATE(t.date), c.id`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []DayTotal
	sums := map[string]decimal.Decimal{}
	idx := map[string]int{}
	for rows.Next() {
		var day string
		var minor, decimals int64
		var rate decimal.Decimal
		if err := rows.Scan(&day, &minor, &decimals, &rate); err != nil {
			return nil
		}
		if _, ok := idx[day]; !ok {
			idx[day] = len(out)
			out = append(out, DayTotal{Day: day})
		}
		sums[day] = sums[day].Add(toBase(minor, decimals, rate))
	}
	if rows.Err() != nil {
		return nil
	}
	for i := range out {
		out[i].Total = money.FromDecimal(sums[out[i].Day], base)
	}
	counts, err := sqlDB.QueryContext(ctx, `
		SELECT DATE(t.date), COUNT(DISTINCT t.id)
		`+lineFrom+`
		`+where+` GROUP BY DATE(t.date)`, args...)
	if err != nil {
		return nil
	}
	defer counts.Close()
	for counts.Next() {
		var day string
		var n int
		if err := counts.Scan(&day, &n); err != nil {
			return nil
		}
		if i, ok := idx[day]; ok {
			out[i].Count = n
		}
	}
	return out
}

type PeriodTotal struct {
	Key   string
	Total money.Money
}

// GroupedByPeriod is the total per period (see PeriodExpr) in the base
// currency.
func GroupedByPeriod(
	ctx context.Context,
	sqlDB store.DB,
	w ReportWhere,
	groupBy string,
	base money.Unit,
) []PeriodTotal {
	where, args := Clause(w)
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT `+PeriodExpr(groupBy)+` as period_date, SUM(l.amount), c.decimals, c.rate
		`+lineFrom+`
		`+where+` GROUP BY period_date, c.id`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []PeriodTotal
	sums := map[string]decimal.Decimal{}
	idx := map[string]int{}
	for rows.Next() {
		var key string
		var minor, decimals int64
		var rate decimal.Decimal
		if err := rows.Scan(&key, &minor, &decimals, &rate); err != nil {
			return nil
		}
		if _, ok := idx[key]; !ok {
			idx[key] = len(out)
			out = append(out, PeriodTotal{Key: key})
		}
		sums[key] = sums[key].Add(toBase(minor, decimals, rate))
	}
	for i := range out {
		out[i].Total = money.FromDecimal(sums[out[i].Key], base)
	}
	return out
}
