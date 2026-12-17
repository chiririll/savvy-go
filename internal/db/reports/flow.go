package reports

import (
	"context"

	"github.com/shopspring/decimal"

	"savvy-go/internal/db/filter"
	"savvy-go/internal/store"
)

type FlowCategory struct {
	ID   int64
	Name string
}

type FlowAccount struct {
	ID                 int64
	Name, CurrencyCode string
	Service            bool
}

type FlowLine struct {
	Category, Parent FlowCategory
	CategoryType     string
	AmountBase       decimal.Decimal
}

type FlowPayment struct {
	Account FlowAccount
	Minor   int64
	Base    decimal.Decimal
}

// scan reads the common payment projection following any leading columns.
func (p *FlowPayment) scan(scan func(...any) error, leading ...any) error {
	var decimals int64
	var rate decimal.Decimal
	err := scan(append(leading, &p.Account.ID, &p.Account.Name, &p.Account.CurrencyCode, &p.Account.Service,
		&p.Minor, &decimals, &rate)...)
	if err == nil {
		p.Base = toBase(p.Minor, decimals, rate)
	}
	return err
}

type FlowTransaction struct {
	Lines    []FlowLine
	Payments []FlowPayment
}

// FlowRows groups matching lines and their transaction's nonzero payments in
// unrounded base currency. Account filters admit transactions; category filters select lines.
func FlowRows(ctx context.Context, db store.DB, w ReportWhere) []FlowTransaction {
	where, args := Clause(w)
	// Keep lines and payments separate: joining them would multiply both sides.
	rows, err := db.QueryContext(ctx, `
		WITH lines AS (
			SELECT t.id AS tx_id, l.seq AS seq, COALESCE(cat.id, 0) AS entity_id,
				COALESCE(cat.name, '') AS name, COALESCE(cat.type, '') AS category_type,
				COALESCE(parent.id, 0) AS parent_id, COALESCE(parent.name, '') AS parent_name,
				l.amount AS amount, c.decimals AS decimals, c.rate AS rate
			`+lineFrom+`
			LEFT JOIN categories parent ON parent.id = cat.parent_id
			`+where+`
		), matched AS (SELECT DISTINCT tx_id FROM lines)
		SELECT tx_id, 0 AS is_payment, seq, entity_id, name, category_type, parent_id, parent_name,
			'' AS currency_code, FALSE AS is_service, amount, decimals, rate FROM lines
		UNION ALL
		SELECT m.tx_id, 1, a.id, a.id, a.name, '', 0, '', c.code, a.is_service, p.amount, c.decimals, c.rate
		FROM matched m
		JOIN payments p ON p.transaction_id = m.tx_id AND p.amount <> 0
		JOIN accounts a ON a.id = p.account_id
		JOIN currencies c ON c.id = a.currency_id
		ORDER BY tx_id, is_payment, seq`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []FlowTransaction
	var prevID int64
	for rows.Next() {
		var id, seq, minor, decimals int64
		var isPayment bool
		var line FlowLine
		var account FlowAccount
		var rate decimal.Decimal
		if err := rows.Scan(&id, &isPayment, &seq, &line.Category.ID, &line.Category.Name, &line.CategoryType,
			&line.Parent.ID, &line.Parent.Name, &account.CurrencyCode, &account.Service, &minor, &decimals, &rate); err != nil {
			return nil
		}
		if len(out) == 0 || prevID != id {
			out = append(out, FlowTransaction{})
			prevID = id
		}
		tx := &out[len(out)-1]
		amount := toBase(minor, decimals, rate)
		if isPayment {
			account.ID, account.Name = line.Category.ID, line.Category.Name
			tx.Payments = append(tx.Payments, FlowPayment{Account: account, Minor: minor, Base: amount})
		} else {
			line.AmountBase = amount
			tx.Lines = append(tx.Lines, line)
		}
	}
	if rows.Err() != nil {
		return nil
	}
	return out
}

type FlowTransfer struct {
	Type      string
	Payments  []FlowPayment
	LinesBase []decimal.Decimal
}

// TransferRows groups confirmed transactions of the requested types with their
// nonzero payments and unrounded lines. Category filters do not apply.
func TransferRows(ctx context.Context, db store.DB, w ReportWhere, types ...string) []FlowTransfer {
	if len(types) == 0 {
		return nil
	}
	where, args := reportAccountTags(`WHERE t.status = 'confirmed' AND t.date >= ? AND t.date <= ?`, []any{w.Start, w.End}, w)
	for _, typ := range types {
		args = append(args, typ)
	}
	rows, err := db.QueryContext(ctx, `
		WITH matched AS (
			SELECT t.id, t.type FROM transactions t
			`+where+` AND t.type IN (`+filter.Placeholders(len(types))+`)
		)
		SELECT m.id, m.type, 0 AS row_kind, 0 AS account_id, '' AS name, '' AS code,
			FALSE AS is_service, 0 AS amount, 0 AS decimals, '1' AS rate FROM matched m
		UNION ALL
		SELECT m.id, m.type, 1, a.id, a.name, c.code, a.is_service, p.amount, c.decimals, c.rate
		FROM matched m
		JOIN payments p ON p.transaction_id = m.id AND p.amount <> 0
		JOIN accounts a ON a.id = p.account_id
		JOIN currencies c ON c.id = a.currency_id
		UNION ALL
		SELECT m.id, m.type, 2, 0, '', '', FALSE, l.amount, c.decimals, c.rate
		FROM matched m
		JOIN transaction_lines l ON l.transaction_id = m.id
		JOIN currencies c ON c.id = l.currency_id
		ORDER BY 1, 3, 4`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []FlowTransfer
	for rows.Next() {
		var id int64
		var kind int
		var typ string
		var amount FlowPayment
		if err := amount.scan(rows.Scan, &id, &typ, &kind); err != nil {
			return nil
		}
		switch kind {
		case 0:
			out = append(out, FlowTransfer{Type: typ})
		case 1:
			tx := &out[len(out)-1]
			tx.Payments = append(tx.Payments, amount)
		case 2:
			tx := &out[len(out)-1]
			tx.LinesBase = append(tx.LinesBase, amount.Base)
		}
	}
	if rows.Err() != nil {
		return nil
	}
	return out
}
