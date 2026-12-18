package reports

import (
	"context"

	"savvy-go/internal/store"
)

// TransactionMonths returns the occupied months of confirmed transactions, newest first.
// A YYYY-MM prefix sorts before every date in that month, so each step can seek
// past the entire month using the transaction date index.
func TransactionMonths(ctx context.Context, db store.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		WITH RECURSIVE occupied(date) AS (
			SELECT (SELECT date FROM transactions
				WHERE status = 'confirmed' AND date IS NOT NULL ORDER BY date DESC LIMIT 1)
			UNION ALL
			SELECT (SELECT date FROM transactions
				WHERE status = 'confirmed' AND date < substr(occupied.date, 1, 7) ORDER BY date DESC LIMIT 1)
			FROM occupied WHERE date IS NOT NULL
		)
		SELECT substr(date, 1, 7) AS month FROM occupied WHERE date IS NOT NULL ORDER BY month DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	months := []string{}
	for rows.Next() {
		var month string
		if err := rows.Scan(&month); err != nil {
			return nil, err
		}
		months = append(months, month)
	}
	return months, rows.Err()
}
