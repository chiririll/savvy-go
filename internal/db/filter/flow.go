package filter

import (
	"context"

	"github.com/shopspring/decimal"

	"savvy-go/internal/money"
	"savvy-go/internal/store"
)

type FlowEntity struct {
	ID           int64
	Name, Color  string
	CurrencyCode string // for accounts
}

type FlowLine struct {
	Category FlowEntity
	Amount   money.Money
}

type FlowPayment struct {
	Account FlowEntity
	Amount  money.Money
}

type FlowTransaction struct {
	Lines    []FlowLine
	Payments []FlowPayment
}

// FlowRows returns matching lines and same-sign payments grouped by transaction,
// in the base currency. The account filter admits whole transactions, whereas
// the category filter selects individual lines before expense categories roll up
// to their parents. An uncategorised line has a zero Category. Payments keep
// their stored sign: a transfer fee uses the negative (source) side.
func FlowRows(ctx context.Context, db store.DB, w ReportWhere, base money.Unit) []FlowTransaction {
	var sign string
	switch w.Type {
	case "income":
		sign = ">"
	case "expense":
		sign = "<"
	default:
		return nil
	}

	where, args := Clause(w)
	// Keep lines and payments separate in the result set: there is no stored
	// line-to-payment association, and a join would multiply both sides.
	rows, err := db.QueryContext(ctx, `
		WITH lines AS (
			SELECT t.id AS tx_id, l.seq AS seq,
				COALESCE(parent.id, cat.id, 0) AS entity_id,
				COALESCE(parent.name, cat.name, '') AS name,
				CASE WHEN parent.id IS NOT NULL THEN COALESCE(parent.color, '') ELSE COALESCE(cat.color, '') END AS color,
				l.amount AS amount, c.decimals AS decimals, c.rate AS rate
			`+lineFrom+`
			LEFT JOIN categories parent ON parent.id = cat.parent_id AND cat.type = 'expense'
			`+where+`
		), matched AS (SELECT DISTINCT tx_id FROM lines)
		SELECT tx_id, 0 AS is_payment, seq, entity_id, name, color, '' AS currency_code, amount, decimals, rate FROM lines
		UNION ALL
		SELECT m.tx_id, 1, a.id, a.id, a.name, '', c.code, p.amount, c.decimals, c.rate
		FROM matched m
		JOIN payments p ON p.transaction_id = m.tx_id AND p.amount `+sign+` 0
		JOIN accounts a ON a.id = p.account_id AND a.is_service = 0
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
		var entity FlowEntity
		var rate decimal.Decimal
		if err := rows.Scan(&id, &isPayment, &seq, &entity.ID, &entity.Name, &entity.Color, &entity.CurrencyCode, &minor, &decimals, &rate); err != nil {
			return nil
		}
		if len(out) == 0 || prevID != id {
			out = append(out, FlowTransaction{})
			prevID = id
		}
		tx := &out[len(out)-1]
		amount := money.FromDecimal(toBase(minor, decimals, rate), base)
		if isPayment {
			tx.Payments = append(tx.Payments, FlowPayment{Account: entity, Amount: amount})
		} else {
			tx.Lines = append(tx.Lines, FlowLine{Category: entity, Amount: amount})
		}
	}
	if rows.Err() != nil {
		return nil
	}
	return out
}

type FlowTransfer struct {
	Source, Target FlowEntity
	Amount         money.Money
}

func flowTransferWhere(w ReportWhere) (string, []any) {
	return reportAccountTags(`WHERE t.status = 'confirmed' AND t.date >= ? AND t.date <= ?`, []any{w.Start, w.End}, w)
}

// HasFlowTransfers reports transfer activity, including cross-space transfers
// and local transfers that cannot be drawn. Type and category filters do not apply.
func HasFlowTransfers(ctx context.Context, db store.DB, w ReportWhere) bool {
	where, args := flowTransferWhere(w)
	var found bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM transactions t
		`+where+` AND t.type IN ('transfer', 'transfer_out', 'transfer_in')
	)`, args...).Scan(&found)
	return err == nil && found
}

// TransferRows returns confirmed transfers between two local accounts. Amount
// is the source debit less all fees, not the destination credit. Type and
// category filters do not apply. Transfers with extra nonzero payments have no
// unambiguous source-target pair and are not turned into links.
func TransferRows(ctx context.Context, db store.DB, w ReportWhere, base money.Unit) []FlowTransfer {
	where, args := flowTransferWhere(w)
	rows, err := db.QueryContext(ctx, `
		SELECT t.id, src.id, src.name, sc.code, dst.id, dst.name, dc.code,
			sent.amount, sc.decimals, sc.rate,
			COALESCE(fee.amount, 0), COALESCE(fc.decimals, 0), COALESCE(fc.rate, '1')
		FROM transactions t
		JOIN payments sent ON sent.transaction_id = t.id AND sent.amount < 0
		JOIN payments received ON received.transaction_id = t.id AND received.amount > 0
		JOIN accounts src ON src.id = sent.account_id AND src.is_service = 0
		JOIN accounts dst ON dst.id = received.account_id AND dst.is_service = 0
		JOIN currencies sc ON sc.id = src.currency_id
		JOIN currencies dc ON dc.id = dst.currency_id
		LEFT JOIN transaction_lines fee ON fee.transaction_id = t.id
		LEFT JOIN currencies fc ON fc.id = fee.currency_id
		`+where+` AND t.type = 'transfer'
		AND NOT EXISTS (SELECT 1 FROM payments extra WHERE extra.transaction_id = t.id
			AND extra.amount <> 0 AND extra.account_id NOT IN (src.id, dst.id))
		ORDER BY t.id`, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var out []FlowTransfer
	var id int64
	var transfer FlowTransfer
	var principal decimal.Decimal
	flush := func() {
		if amount := money.FromDecimal(principal, base); amount.IsPositive() {
			transfer.Amount = amount
			out = append(out, transfer)
		}
	}
	for rows.Next() {
		var txID, sent, sentDecimals, fee, feeDecimals int64
		var next FlowTransfer
		var sentRate, feeRate decimal.Decimal
		if err := rows.Scan(&txID, &next.Source.ID, &next.Source.Name, &next.Source.CurrencyCode,
			&next.Target.ID, &next.Target.Name, &next.Target.CurrencyCode,
			&sent, &sentDecimals, &sentRate, &fee, &feeDecimals, &feeRate); err != nil {
			return nil
		}
		if transfer.Source.ID == 0 || txID != id {
			flush()
			id, transfer = txID, next
			principal = toBase(sent, sentDecimals, sentRate).Neg()
		}
		principal = principal.Sub(toBase(fee, feeDecimals, feeRate))
	}
	if rows.Err() != nil {
		return nil
	}
	flush()
	return out
}
