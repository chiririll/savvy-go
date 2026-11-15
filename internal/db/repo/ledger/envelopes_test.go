package ledger_test

import (
	"testing"
	"time"

	ledgerrepo "savvy-go/internal/db/repo/ledger"
	"savvy-go/internal/money"
)

func (f *fixture) envelope(t *testing.T, name string) int64 {
	t.Helper()
	order, err := f.repo.NextEnvelopeOrder(ctx)
	if err != nil {
		t.Fatal(err)
	}
	id, err := f.repo.InsertEnvelope(ctx, name, order, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestEnvelopeRoundTrip(t *testing.T) {
	f := newFixture(t)
	usd := money.Unit{ID: f.usd, Decimals: 2}
	jpy := money.Unit{ID: f.jpy}
	id := f.envelope(t, "Vacation")
	if err := f.repo.ReplaceEnvelopeTargets(ctx, id, []money.Money{money.New(100000, usd), money.New(40000, jpy)}); err != nil {
		t.Fatal(err)
	}
	cap300 := int64(30000)
	if err := f.repo.ReplaceEnvelopeSources(ctx, id, []ledgerrepo.EnvelopeSource{
		{AccountID: f.yen}, {AccountID: f.cash, Cap: &cap300},
	}); err != nil {
		t.Fatal(err)
	}

	list, err := f.repo.Envelopes(ctx, nil)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v, %v", list, err)
	}
	e := list[0]
	if e.Name != "Vacation" || e.ClosedAt != nil {
		t.Fatalf("envelope = %+v", e)
	}
	if len(e.Targets) != 2 || !e.Targets[0].Equal(money.New(100000, usd)) || !e.Targets[1].Equal(money.New(40000, jpy)) {
		t.Fatalf("targets = %v", e.Targets)
	}
	if len(e.Sources) != 2 || e.Sources[0].AccountID != f.yen || e.Sources[0].Cap != nil ||
		e.Sources[1].AccountID != f.cash || e.Sources[1].Cap == nil || *e.Sources[1].Cap != 30000 {
		t.Fatalf("sources = %+v", e.Sources)
	}

	// Replacing is whole: the old rows are gone.
	if err := f.repo.ReplaceEnvelopeTargets(ctx, id, []money.Money{money.New(5, usd)}); err != nil {
		t.Fatal(err)
	}
	got, _ := f.repo.Envelopes(ctx, &id)
	if len(got) != 1 || len(got[0].Targets) != 1 {
		t.Fatalf("after replace = %+v", got)
	}
}

func TestEnvelopeOrderCloseAndDelete(t *testing.T) {
	f := newFixture(t)
	a, b := f.envelope(t, "A"), f.envelope(t, "B")
	if err := f.repo.SetEnvelopeSortOrder(ctx, a, 5); err != nil {
		t.Fatal(err)
	}
	list, _ := f.repo.Envelopes(ctx, nil)
	if list[0].ID != b || list[1].ID != a {
		t.Fatalf("order = %d, %d", list[0].ID, list[1].ID)
	}

	now := time.Now().UTC()
	if err := f.repo.SetEnvelopeClosed(ctx, a, &now, now); err != nil {
		t.Fatal(err)
	}
	got, _ := f.repo.Envelopes(ctx, &a)
	if got[0].ClosedAt == nil {
		t.Fatal("closed_at not stored")
	}
	if err := f.repo.SetEnvelopeClosed(ctx, a, nil, now); err != nil {
		t.Fatal(err)
	}
	got, _ = f.repo.Envelopes(ctx, &a)
	if got[0].ClosedAt != nil {
		t.Fatal("reopen did not clear closed_at")
	}

	if err := f.repo.DeleteEnvelope(ctx, a); err != nil {
		t.Fatal(err)
	}
	if list, _ := f.repo.Envelopes(ctx, nil); len(list) != 1 {
		t.Fatalf("after delete = %d", len(list))
	}
}

func TestDeletingAnAccountDropsItsEnvelopeSources(t *testing.T) {
	f := newFixture(t)
	id := f.envelope(t, "E")
	if err := f.repo.ReplaceEnvelopeSources(ctx, id, []ledgerrepo.EnvelopeSource{{AccountID: f.yen}, {AccountID: f.cash}}); err != nil {
		t.Fatal(err)
	}
	if err := f.repo.DeleteAccount(ctx, f.yen); err != nil {
		t.Fatal(err)
	}
	got, _ := f.repo.Envelopes(ctx, &id)
	if len(got[0].Sources) != 1 || got[0].Sources[0].AccountID != f.cash {
		t.Fatalf("sources = %+v", got[0].Sources)
	}
}

func TestCurrencyInUseCountsEnvelopeTargets(t *testing.T) {
	f := newFixture(t)
	eur, err := f.repo.InsertCurrency(ctx, ledgerrepo.Currency{Code: "EUR", Name: "Euro", Symbol: "€", Decimals: 2}, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if f.repo.CurrencyInUse(ctx, eur) {
		t.Fatal("unused currency reported in use")
	}
	id := f.envelope(t, "E")
	if err := f.repo.ReplaceEnvelopeTargets(ctx, id, []money.Money{money.New(100, money.Unit{ID: eur, Decimals: 2})}); err != nil {
		t.Fatal(err)
	}
	if !f.repo.CurrencyInUse(ctx, eur) {
		t.Fatal("currency of an envelope target must be in use")
	}
}
