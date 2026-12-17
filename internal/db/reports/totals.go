package reports

import (
	"context"
	"database/sql"
	"sort"

	"github.com/shopspring/decimal"

	"savvy-go/internal/money"
	"savvy-go/internal/store"
)

// SumByType is the total of the matching lines in the base currency.
func SumByType(ctx context.Context, sqlDB store.DB, w ReportWhere, base money.Unit) money.Money {
	where, args := Clause(w)
	total := decimal.Zero
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT COALESCE(SUM(l.amount), 0), c.decimals, c.rate
		`+lineFrom+`
		`+where+` GROUP BY c.id`, args...)
	if err != nil {
		return money.Zero(base)
	}
	defer rows.Close()
	for rows.Next() {
		var minor, decimals int64
		var rate decimal.Decimal
		if err := rows.Scan(&minor, &decimals, &rate); err != nil {
			return money.Zero(base)
		}
		total = total.Add(toBase(minor, decimals, rate))
	}
	return money.FromDecimal(total, base)
}

type CatTotal struct {
	ID    int64
	Name  string
	Icon  sql.NullString
	Color sql.NullString
	// ParentID is the category's parent, 0 for a top-level one.
	ParentID int64
	Total    money.Money
}

// SumGroupedByCategory is the total per category in the base currency, largest
// first. Uncategorised lines are left out.
func SumGroupedByCategory(ctx context.Context, sqlDB store.DB, w ReportWhere, base money.Unit) []CatTotal {
	where, args := Clause(w)
	where += ` AND l.category_id IS NOT NULL`
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT cat.id, cat.name, cat.icon, cat.color, COALESCE(cat.parent_id, 0), SUM(l.amount), c.decimals, c.rate
		`+lineFrom+`
		`+where+`
		GROUP BY cat.id, cat.name, cat.icon, cat.color, cat.parent_id, c.id`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []CatTotal
	sums := map[int64]decimal.Decimal{}
	idx := map[int64]int{}
	for rows.Next() {
		var x CatTotal
		var minor, decimals int64
		var rate decimal.Decimal
		if err := rows.Scan(&x.ID, &x.Name, &x.Icon, &x.Color, &x.ParentID, &minor, &decimals, &rate); err != nil {
			return nil
		}
		if _, ok := idx[x.ID]; !ok {
			idx[x.ID] = len(out)
			out = append(out, x)
		}
		sums[x.ID] = sums[x.ID].Add(toBase(minor, decimals, rate))
	}
	for i := range out {
		out[i].Total = money.FromDecimal(sums[out[i].ID], base)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Total.Cmp(out[j].Total) > 0 })
	return out
}
