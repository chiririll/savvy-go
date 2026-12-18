package reports_test

import (
	"reflect"
	"testing"

	"savvy-go/internal/db/dbtest"
	reportdb "savvy-go/internal/db/reports"
)

func TestTransactionMonths(t *testing.T) {
	db := dbtest.Space(t)
	assertMonths := func(want []string) {
		t.Helper()
		got, err := reportdb.TransactionMonths(ctx, db)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("TransactionMonths() = %v, %v; want %v", got, err, want)
		}
	}
	assertMonths([]string{})

	_, err := db.ExecContext(ctx, `INSERT INTO transactions (type, status, date) VALUES
		('expense', 'confirmed', '2014-12-30'),
		('transfer', 'confirmed', '2025-04-15'),
		('income', 'confirmed', '2025-04-30'),
		('expense', 'confirmed', '2025-01-01'),
		('expense', 'pending', '2025-03-05'),
		('expense', 'skipped', '2026-01-01'),
		('expense', 'pending', NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	assertMonths([]string{"2025-04", "2025-01", "2014-12"})

	if _, err := db.ExecContext(ctx, `UPDATE transactions SET status = 'confirmed', date = '2025-05-01' WHERE date = '2025-03-05'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM transactions WHERE date = '2025-01-01'`); err != nil {
		t.Fatal(err)
	}
	assertMonths([]string{"2025-05", "2025-04", "2014-12"})
}
