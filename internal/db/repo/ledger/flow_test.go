package ledger_test

import (
	"testing"
	"time"

	"savvy-go/internal/db/filter"
	ledgerrepo "savvy-go/internal/db/repo/ledger"
	"savvy-go/internal/money"
)

func TestFlowRowsGroupsMatchingLinesAndSignedPayments(t *testing.T) {
	r := newReportFixture(t)
	color := "#123456"
	if err := r.repo.UpdateCategory(ctx, r.food, ledgerrepo.Category{Name: "Food", Type: "expense", Color: &color}, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	child, err := r.repo.InsertCategory(ctx, ledgerrepo.Category{Name: "Cafe", Type: "expense", ParentID: &r.food}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	r.post(t, "expense", "", "2026-01-31", []pay{{r.cash, -500}, {r.yen, -300}},
		[]line{{&child, r.jpy, 500}, {&child, r.jpy, 500}, {&r.other, r.usd, 200}}, r.trip)

	base := r.usdUnit()
	w := r.where("expense")
	w.AccountIDs = []int64{r.yen}
	w.CategoryID = child
	w.CategoryIDs = []int64{child, r.food}
	w.TagIDs = []int64{r.trip}
	got := filter.FlowRows(ctx, r.repo.DB, w, base)
	if len(got) != 1 || len(got[0].Lines) != 2 || len(got[0].Payments) != 2 {
		t.Fatalf("want one transaction with two matching lines and both payments, got %+v", got)
	}
	for _, l := range got[0].Lines {
		if want := (filter.FlowEntity{ID: r.food, Name: "Food", Color: color}); l.Category != want {
			t.Errorf("category = %+v, want parent %+v", l.Category, want)
		}
		wantMoney(t, "converted line", l.Amount, "3.30", base)
	}
	p := got[0].Payments
	if p[0].Account.ID != r.cash || p[1].Account.ID != r.yen {
		t.Fatalf("payments = %+v", p)
	}
	wantMoney(t, "cash payment", p[0].Amount, "-5", base)
	wantMoney(t, "yen payment", p[1].Amount, "-1.98", base)

	// An account filter also matches a change payment, without returning it.
	r.post(t, "expense", "", "2026-01-31", []pay{{r.cash, -1000}, {r.yen, 100}},
		[]line{{&child, r.usd, 900}}, r.trip)
	got = filter.FlowRows(ctx, r.repo.DB, w, base)
	if len(got) != 2 || len(got[1].Payments) != 1 || got[1].Payments[0].Account.ID != r.cash {
		t.Fatalf("want the expense debit but not its change payment, got %+v", got)
	}

	r.post(t, "income", "", "2026-01-31", []pay{{r.cash, 1000}, {r.yen, -100}},
		[]line{{&r.salary, r.usd, 900}}, r.trip)
	w.Type = "income"
	w.CategoryID, w.CategoryIDs = 0, nil
	got = filter.FlowRows(ctx, r.repo.DB, w, base)
	if len(got) != 1 || len(got[0].Lines) != 1 || len(got[0].Payments) != 1 || got[0].Payments[0].Account.ID != r.cash {
		t.Fatalf("want income and its positive payment only, got %+v", got)
	}
	wantMoney(t, "income payment", got[0].Payments[0].Amount, "10", base)
}

func TestFlowRowsTotalsAndFeeAttribution(t *testing.T) {
	r := newReportFixture(t)
	r.post(t, "transfer", "", "2026-01-12", []pay{{r.yen, -1000}, {r.cash, 600}}, []line{{nil, r.jpy, 100}})
	w, base := r.where("expense"), r.usdUnit()
	got := filter.FlowRows(ctx, r.repo.DB, w, base)
	if len(got) != 7 {
		t.Fatalf("want seven confirmed January transactions with expense lines, got %+v", got)
	}
	sum := money.Zero(base)
	for _, tx := range got {
		for _, l := range tx.Lines {
			sum = sum.Add(l.Amount)
		}
	}
	wantMoney(t, "flow line sum", sum, "52.54", base)
	wantMoney(t, "report total", filter.SumByType(ctx, r.repo.DB, w, base), "52.54", base)
	uncategorisedFee := got[len(got)-1]
	if len(uncategorisedFee.Lines) != 1 || uncategorisedFee.Lines[0].Category != (filter.FlowEntity{}) ||
		len(uncategorisedFee.Payments) != 1 || uncategorisedFee.Payments[0].Account.ID != r.yen {
		t.Fatalf("want an uncategorised fee on the sending account, got %+v", uncategorisedFee)
	}
	wantMoney(t, "uncategorised fee", uncategorisedFee.Lines[0].Amount, "0.66", base)

	// A filter on the receiving account still attributes the fee to the source.
	w.AccountIDs, w.CategoryIDs = []int64{r.yen}, []int64{r.fees}
	got = filter.FlowRows(ctx, r.repo.DB, w, base)
	if len(got) != 1 || len(got[0].Lines) != 1 || len(got[0].Payments) != 1 || got[0].Payments[0].Account.ID != r.cash {
		t.Fatalf("want the fee and debit on the sending account only, got %+v", got)
	}
	wantMoney(t, "fee line", got[0].Lines[0].Amount, "2", base)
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
	if got := filter.FlowRows(ctx, r.repo.DB, w, base); len(got) != 0 {
		t.Fatalf("want no flow rows for space mirrors or debt, got %+v", got)
	}
	wantMoney(t, "report expenses", filter.SumByType(ctx, r.repo.DB, w, base), "0", base)
}

func TestHasFlowTransfersIncludesUndrawnSpaceTransfers(t *testing.T) {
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
			w := filter.ReportWhere{
				Type: "expense", Start: tt.date, End: tt.date, CategoryID: r.food, CategoryIDs: []int64{r.other},
				AccountIDs: []int64{tt.account}, TagIDs: []int64{tt.tag},
			}
			if got := filter.HasFlowTransfers(ctx, r.repo.DB, w); got != tt.want {
				t.Errorf("HasFlowTransfers = %v, want %v", got, tt.want)
			}
			if got := filter.TransferRows(ctx, r.repo.DB, w, r.usdUnit()); len(got) != 0 {
				t.Errorf("want no drawable transfers, got %+v", got)
			}
		})
	}
}

func TestTransferRowsUsesSourcePrincipalAndTransactionFilters(t *testing.T) {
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

	w, base := r.where("expense"), r.usdUnit()
	w.CategoryID, w.CategoryIDs = r.food, []int64{r.other}
	w.TagIDs, w.AccountIDs = []int64{r.trip}, []int64{r.cash}
	got := filter.TransferRows(ctx, r.repo.DB, w, base)
	if len(got) != 1 || got[0].Source.ID != r.yen || got[0].Source.Name != "Yen" || got[0].Target.ID != r.cash || got[0].Target.Name != "Cash" {
		t.Fatalf("want one tagged local transfer from Yen to Cash, got %+v", got)
	}
	wantMoney(t, "source principal", got[0].Amount, "66", base)

	// The fixture's earlier transfer has no tag and is the only transfer that day.
	localOnly := filter.ReportWhere{Start: "2026-01-05", End: "2026-01-05", AccountIDs: []int64{r.cash}}
	if !filter.HasFlowTransfers(ctx, r.repo.DB, localOnly) {
		t.Error("want activity for a local transfer")
	}

	w.AccountIDs = []int64{space}
	if got := filter.TransferRows(ctx, r.repo.DB, w, base); len(got) != 0 {
		t.Fatalf("want no transfers matching the space account, got %+v", got)
	}
}
