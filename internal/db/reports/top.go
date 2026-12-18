package reports

import (
	"context"
	"database/sql"
	"sort"

	"github.com/shopspring/decimal"

	"savvy-go/internal/db/filter"
	"savvy-go/internal/money"
	"savvy-go/internal/store"
)

// TopRow is one transaction; Amount is what its matching lines add up to,
// converted to the base currency. The category is that of its largest line and
// the account that of its largest payment on the side of the money that moved
// (out for an expense, in for income); AccID is 0 when it has none.
type TopRow struct {
	ID          int64
	Description sql.NullString
	Date        sql.NullString
	Amount      money.Money
	CatID       sql.NullInt64
	CatName     sql.NullString
	Icon        sql.NullString
	Color       sql.NullString
	AccID       int64
	AccName     sql.NullString
	// CatCount and AccCount are how many distinct categories the lines and
	// how many accounts the moving payments touch. CatID and AccID are the
	// largest of each.
	CatCount int
	AccCount int
}

// TopTransactions are the largest transactions by value in the base currency.
// The transactions are picked by an approximate value in SQL, then their lines
// and payments are read to total them exactly.
func TopTransactions(ctx context.Context, sqlDB store.DB, w ReportWhere, limit int, base money.Unit) []TopRow {
	where, args := Clause(w)
	pickArgs := append(append([]any{}, args...), limit)
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT t.id, t.description, t.date
		`+lineFrom+`
		`+where+`
		GROUP BY t.id
		ORDER BY SUM(l.amount * COALESCE(NULLIF(CAST(c.rate AS REAL), 0), 1) / pow(10, c.decimals)) DESC, t.id DESC
		LIMIT ?`, pickArgs...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []TopRow
	var ids []any
	for rows.Next() {
		var x TopRow
		if err := rows.Scan(&x.ID, &x.Description, &x.Date); err != nil {
			return nil
		}
		out = append(out, x)
		ids = append(ids, x.ID)
	}
	if rows.Err() != nil || len(out) == 0 {
		return out
	}
	at := make(map[int64]*TopRow, len(out))
	for i := range out {
		at[out[i].ID] = &out[i]
	}
	lineWhere := where + ` AND t.id IN (` + filter.Placeholders(len(ids)) + `)`
	if err := fillTopLines(ctx, sqlDB, lineWhere, append(args, ids...), at, base); err != nil {
		return nil
	}
	if err := fillTopPayments(ctx, sqlDB, w.Type, ids, at); err != nil {
		return nil
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Amount.Cmp(out[j].Amount) > 0 })
	return out
}

func fillTopLines(ctx context.Context, sqlDB store.DB, where string, args []any, at map[int64]*TopRow, base money.Unit) error {
	lines, err := sqlDB.QueryContext(ctx, `
		SELECT t.id, l.amount, c.decimals, c.rate, cat.id, cat.name, cat.icon, cat.color
		`+lineFrom+`
		`+where+`
		ORDER BY t.id, l.seq`, args...)
	if err != nil {
		return err
	}
	defer lines.Close()
	totals := map[int64]decimal.Decimal{}
	largest := map[int64]decimal.Decimal{}
	cats := map[int64]map[int64]bool{}
	for lines.Next() {
		var id, minor, decimals int64
		var rate decimal.Decimal
		var catID sql.NullInt64
		var name, icon, color sql.NullString
		if err := lines.Scan(&id, &minor, &decimals, &rate, &catID, &name, &icon, &color); err != nil {
			return err
		}
		v := toBase(minor, decimals, rate)
		totals[id] = totals[id].Add(v)
		x := at[id]
		if catID.Valid {
			if cats[id] == nil {
				cats[id] = map[int64]bool{}
			}
			cats[id][catID.Int64] = true
		}
		if best, seen := largest[id]; !seen || v.GreaterThan(best) {
			largest[id] = v
			x.CatID, x.CatName, x.Icon, x.Color = catID, name, icon, color
		}
	}
	if err := lines.Err(); err != nil {
		return err
	}
	for id, row := range at {
		row.Amount = money.FromDecimal(totals[id], base)
		row.CatCount = len(cats[id])
	}
	return nil
}

func fillTopPayments(ctx context.Context, sqlDB store.DB, kind string, ids []any, at map[int64]*TopRow) error {
	// An expense moved money out of its accounts, income into them.
	side := `p.amount < 0`
	if kind == "income" {
		side = `p.amount > 0`
	}
	pays, err := sqlDB.QueryContext(ctx, `
		SELECT p.transaction_id, p.amount, c.decimals, c.rate, a.id, a.name
		FROM payments p
		JOIN accounts a ON a.id = p.account_id
		JOIN currencies c ON c.id = a.currency_id
		WHERE `+side+` AND p.transaction_id IN (`+filter.Placeholders(len(ids))+`)
		ORDER BY p.transaction_id, a.id`, ids...)
	if err != nil {
		return err
	}
	defer pays.Close()
	moved := map[int64]decimal.Decimal{}
	accs := map[int64]map[int64]bool{}
	for pays.Next() {
		var id, minor, decimals, accID int64
		var rate decimal.Decimal
		var name sql.NullString
		if err := pays.Scan(&id, &minor, &decimals, &rate, &accID, &name); err != nil {
			return err
		}
		v := toBase(minor, decimals, rate).Abs()
		x := at[id]
		if accs[id] == nil {
			accs[id] = map[int64]bool{}
		}
		accs[id][accID] = true
		if best, seen := moved[id]; !seen || v.GreaterThan(best) {
			moved[id] = v
			x.AccID, x.AccName = accID, name
		}
	}
	if err := pays.Err(); err != nil {
		return err
	}
	for id, row := range at {
		row.AccCount = len(accs[id])
	}
	return nil
}
