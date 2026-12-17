package reports_test

import (
	"testing"
	"time"

	ledgerrepo "savvy-go/internal/db/repo/ledger"
	reportdb "savvy-go/internal/db/reports"
	"savvy-go/internal/money"
)

func TestFlowRowsGroupsMatchingLinesAndSignedPayments(t *testing.T) {
	r := newReportFixture(t)

	child, err := r.repo.InsertCategory(ctx, ledgerrepo.Category{Name: "Cafe", Type: "expense", ParentID: &r.food}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	r.post(t, "expense", "", "2026-01-31", []pay{{r.cash, -500}, {r.yen, -300}},
		[]line{{&child, r.jpy, 500}, {&child, r.jpy, 500}, {&r.other, r.usd, 200}}, r.trip)

	w := r.where("expense")
	w.AccountIDs = []int64{r.yen}
	w.CategoryID = child
	w.CategoryIDs = []int64{child, r.food}
	w.TagIDs = []int64{r.trip}
	got := reportdb.FlowRows(ctx, r.repo.DB, w)
	if len(got) != 1 || len(got[0].Lines) != 2 || len(got[0].Payments) != 2 {
		t.Fatalf("want one transaction with two matching lines and both payments, got %+v", got)
	}
	for _, l := range got[0].Lines {
		if l.Category != (reportdb.FlowCategory{ID: child, Name: "Cafe"}) ||
			l.Parent != (reportdb.FlowCategory{ID: r.food, Name: "Food"}) || l.CategoryType != "expense" {
			t.Errorf("want original category and its parent, got %+v", l)
		}
		if !l.AmountBase.Equal(dec("3.30")) {
			t.Errorf("converted line = %s, want 3.30", l.AmountBase)
		}
	}
	p := got[0].Payments
	if p[0].Account.ID != r.cash || p[1].Account.ID != r.yen {
		t.Fatalf("payments = %+v", p)
	}
	if p[0].Minor != -500 || !p[0].Base.Equal(dec("-5")) || p[1].Minor != -300 || !p[1].Base.Equal(dec("-1.98")) {
		t.Fatalf("want stored payments and converted amounts, got %+v", p)
	}

	// An account filter matches an entire transaction, including change.
	r.post(t, "expense", "", "2026-01-31", []pay{{r.cash, -1000}, {r.yen, 100}},
		[]line{{&child, r.usd, 900}}, r.trip)
	got = reportdb.FlowRows(ctx, r.repo.DB, w)
	if len(got) != 2 || len(got[1].Payments) != 2 || got[1].Payments[0].Account.ID != r.cash || got[1].Payments[1].Minor != 100 {
		t.Fatalf("want the debit and change payment, got %+v", got)
	}

	r.post(t, "income", "", "2026-01-31", []pay{{r.cash, 1000}, {r.yen, -100}},
		[]line{{&r.salary, r.usd, 900}}, r.trip)
	w.Type = "income"
	w.CategoryID, w.CategoryIDs = 0, nil
	got = reportdb.FlowRows(ctx, r.repo.DB, w)
	if len(got) != 1 || len(got[0].Lines) != 1 || len(got[0].Payments) != 2 || got[0].Payments[0].Minor != 1000 {
		t.Fatalf("want income and both payments, got %+v", got)
	}
}

func TestFlowRowsReturnsTotalsAndFeePayments(t *testing.T) {
	r := newReportFixture(t)
	r.post(t, "transfer", "", "2026-01-12", []pay{{r.yen, -1000}, {r.cash, 600}}, []line{{nil, r.jpy, 100}})
	w, base := r.where("expense"), r.usdUnit()
	got := reportdb.FlowRows(ctx, r.repo.DB, w)
	if len(got) != 7 {
		t.Fatalf("want seven confirmed January transactions with expense lines, got %+v", got)
	}
	sum := money.Zero(base)
	for _, tx := range got {
		for _, l := range tx.Lines {
			sum = sum.Add(money.FromDecimal(l.AmountBase, base))
		}
	}
	wantMoney(t, "flow line sum", sum, "52.54", base)
	wantMoney(t, "report total", reportdb.SumByType(ctx, r.repo.DB, w, base), "52.54", base)
	uncategorisedFee := got[len(got)-1]
	if len(uncategorisedFee.Lines) != 1 || uncategorisedFee.Lines[0].Category != (reportdb.FlowCategory{}) ||
		len(uncategorisedFee.Payments) != 2 || uncategorisedFee.Payments[1].Account.ID != r.yen {
		t.Fatalf("want an uncategorised fee with both payments, got %+v", uncategorisedFee)
	}
	wantMoney(t, "uncategorised fee", money.FromDecimal(uncategorisedFee.Lines[0].AmountBase, base), "0.66", base)

	// Filtering by the receiving account retains the source payment.
	w.AccountIDs, w.CategoryIDs = []int64{r.yen}, []int64{r.fees}
	got = reportdb.FlowRows(ctx, r.repo.DB, w)
	if len(got) != 1 || len(got[0].Lines) != 1 || len(got[0].Payments) != 2 || got[0].Payments[0].Account.ID != r.cash {
		t.Fatalf("want the fee line and both payments, got %+v", got)
	}
	wantMoney(t, "fee line", money.FromDecimal(got[0].Lines[0].AmountBase, base), "2", base)
}

func TestFlowRowsExcludeDebtAndSpaceMirrors(t *testing.T) {
	r := newReportFixture(t)
	space, err := r.repo.InsertAccount(ctx, ledgerrepo.AccountFields{
		Name: "Other space", Type: "space", CurrencyID: r.usd, InitialBalance: money.Zero(r.usdUnit()),
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	date := "2026-01-31"
	// Inject lines through the repository: mirrors are created without fees,
	// and the ledger rejects debt lines, but the schema allows these rows.
	r.post(t, "transfer_out", "", date, []pay{{r.cash, -1000}, {space, 1000}}, []line{{nil, r.usd, 200}, {&r.fees, r.usd, 200}})
	r.post(t, "transfer_in", "", date, []pay{{space, -1000}, {r.cash, 1000}}, []line{{&r.fees, r.usd, 300}})
	debt := r.debt(t, "Ann", "owed_to_me", 10000)
	r.post(t, "debt_lend", "", date, []pay{{r.cash, -1000}, {debt, 1000}}, []line{{&r.fees, r.usd, 400}})

	w, base := r.where("expense"), r.usdUnit()
	w.Start = date
	if got := reportdb.FlowRows(ctx, r.repo.DB, w); len(got) != 0 {
		t.Fatalf("want no flow rows for space mirrors or debt, got %+v", got)
	}
	wantMoney(t, "report expenses", reportdb.SumByType(ctx, r.repo.DB, w, base), "0", base)
}

func TestTransferRowsFiltersSpaceTransfers(t *testing.T) {
	r := newReportFixture(t)
	space, err := r.repo.InsertAccount(ctx, ledgerrepo.AccountFields{
		Name: "Other space", Type: "space", CurrencyID: r.usd, InitialBalance: money.Zero(r.usdUnit()),
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	out := []pay{{r.cash, -1000}, {space, 1000}}
	in := []pay{{r.cash, 1000}, {space, -1000}}
	r.post(t, "transfer_out", "pending", "2026-02-01", out, nil, r.trip)
	r.post(t, "transfer_in", "skipped", "2026-02-01", in, nil, r.trip)
	r.post(t, "expense", "", "2026-02-01", []pay{{r.cash, -1000}}, []line{{&r.food, r.usd, 1000}}, r.trip)
	r.post(t, "transfer_out", "", "2026-02-02", out, nil, r.trip)
	r.post(t, "transfer_in", "", "2026-02-03", in, nil, r.trip)

	for _, tt := range []struct {
		name, date string
		account    int64
		tag        int64
		want       bool
	}{
		{"pending and skipped do not count", "2026-02-01", r.cash, r.trip, false},
		{"outgoing", "2026-02-02", space, r.trip, true},
		{"incoming", "2026-02-03", r.cash, r.trip, true},
		{"wrong account", "2026-02-02", r.yen, r.trip, false},
		{"wrong tag", "2026-02-02", r.cash, r.trip + 1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := reportdb.ReportWhere{
				Type: "expense", Start: tt.date, End: tt.date, CategoryID: r.food, CategoryIDs: []int64{r.other},
				AccountIDs: []int64{tt.account}, TagIDs: []int64{tt.tag},
			}
			got := reportdb.TransferRows(ctx, r.repo.DB, w, "transfer_out", "transfer_in")
			if (len(got) == 1) != tt.want {
				t.Errorf("TransferRows = %+v, want a match: %v", got, tt.want)
			}
		})
	}
}

func TestTransferRowsFiltersAndReturnsSourceData(t *testing.T) {
	r := newReportFixture(t)
	space, err := r.repo.InsertAccount(ctx, ledgerrepo.AccountFields{
		Name: "Other space", Type: "space", CurrencyID: r.jpy, InitialBalance: money.Zero(r.unit(r.jpy)),
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	pays := []pay{{r.yen, -10200}, {r.cash, 6100}}
	// The proceeds differ from the converted source principal; the fee is on top.
	r.post(t, "transfer", "", "2026-01-31", pays, []line{{nil, r.jpy, 100}, {&r.fees, r.jpy, 100}}, r.trip)
	r.post(t, "transfer", "pending", "2026-01-31", pays, nil, r.trip)
	r.post(t, "transfer", "skipped", "2026-01-31", pays, nil, r.trip)
	r.post(t, "transfer", "", "2026-02-01", pays, nil, r.trip)
	r.post(t, "transfer_out", "", "2026-01-31", []pay{{r.cash, -1000}, {space, 1500}}, nil, r.trip)
	r.post(t, "transfer", "", "2026-01-31", []pay{{r.cash, -1000}, {space, 1500}}, nil, r.trip)
	third, err := r.repo.InsertAccount(ctx, ledgerrepo.AccountFields{
		Name: "Third", Type: "cash", CurrencyID: r.usd, InitialBalance: money.Zero(r.unit(r.usd)),
	}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	r.post(t, "transfer", "", "2026-01-31", []pay{{r.yen, -10200}, {r.cash, 6100}, {third, 600}}, nil, r.trip)

	w := r.where("expense")
	w.CategoryID, w.CategoryIDs = r.food, []int64{r.other}
	w.TagIDs, w.AccountIDs = []int64{r.trip}, []int64{r.cash}
	got := reportdb.TransferRows(ctx, r.repo.DB, w, "transfer")
	if len(got) != 3 || len(got[0].Payments) != 2 || len(got[1].Payments) != 2 || len(got[2].Payments) != 3 {
		t.Fatalf("want all three confirmed local-type rows and their payments, got %+v", got)
	}
	if payment := got[0].Payments[1]; payment.Account.ID != r.yen || payment.Minor != -10200 || !payment.Base.Equal(dec("-67.32")) {
		t.Errorf("want Yen source payment worth -67.32, got %+v", payment)
	}
	if payment := got[0].Payments[0]; payment.Account.ID != r.cash || payment.Minor != 6100 {
		t.Errorf("want Cash destination payment, got %+v", payment)
	}
	if lines := got[0].LinesBase; len(lines) != 2 || !lines[0].Equal(dec("0.66")) || !lines[1].Equal(dec("0.66")) {
		t.Errorf("lines = %v, want [0.66 0.66]", lines)
	}

	w.AccountIDs = []int64{space}
	if got := reportdb.TransferRows(ctx, r.repo.DB, w, "transfer"); len(got) != 1 {
		t.Fatalf("want the local-type row matching the space account, got %+v", got)
	}
}
