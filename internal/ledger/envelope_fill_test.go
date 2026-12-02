package ledger

import (
	"testing"

	"savvy-go/internal/money"
)

var (
	fillEUR = money.Unit{ID: 1, Decimals: 2}
	fillRSD = money.Unit{ID: 2, Decimals: 0}
)

func fEUR(minor int64) money.Money     { return money.New(minor, fillEUR) }
func fRSD(minor int64) money.Money     { return money.New(minor, fillRSD) }
func capOf(m money.Money) *money.Money { return &m }

func fillAcc(id int64, bal money.Money) FillAccount {
	return FillAccount{ID: id, Balance: bal, Active: true}
}

func wantTarget(t *testing.T, env EnvelopeFill, i int, filled money.Money, complete bool) {
	t.Helper()
	got := env.Targets[i]
	if !got.Filled.Equal(filled) || got.Complete != complete {
		t.Fatalf("envelope %d target %d = filled %s complete %v, want %s %v",
			env.EnvelopeID, i, got.Filled, got.Complete, filled, complete)
	}
}

func wantAccount(t *testing.T, r FillResult, id int64, assigned, unassigned money.Money) {
	t.Helper()
	a, ok := r.Accounts[id]
	if !ok {
		t.Fatalf("account %d missing from result", id)
	}
	if !a.Assigned.Equal(assigned) || !a.Unassigned.Equal(unassigned) {
		t.Fatalf("account %d = assigned %s unassigned %s, want %s %s",
			id, a.Assigned, a.Unassigned, assigned, unassigned)
	}
}

// The worked example of docs/plans/envelopes.md.
func TestFillPlanExample(t *testing.T) {
	const card, savings, cash = 1, 2, 3
	accounts := []FillAccount{
		fillAcc(card, fEUR(100000)), fillAcc(savings, fEUR(80000)), fillAcc(cash, fRSD(60000)),
	}
	envs := []FillEnvelope{
		{ID: 1, Targets: []money.Money{fEUR(60000)}, Sources: []FillSource{{AccountID: card}}},
		{ID: 2, Targets: []money.Money{fEUR(100000), fRSD(40000)},
			Sources: []FillSource{{AccountID: savings}, {AccountID: card}, {AccountID: cash}}},
		{ID: 3, Targets: []money.Money{fEUR(90000)},
			Sources: []FillSource{{AccountID: card}, {AccountID: savings}}},
	}
	r := ComputeFill(accounts, envs)

	if len(r.Envelopes) != 3 {
		t.Fatalf("envelopes = %d", len(r.Envelopes))
	}
	wantTarget(t, r.Envelopes[0], 0, fEUR(60000), true)
	if !r.Envelopes[0].Complete {
		t.Fatal("rent buffer should be complete")
	}
	wantTarget(t, r.Envelopes[1], 0, fEUR(100000), true)
	wantTarget(t, r.Envelopes[1], 1, fRSD(40000), true)
	if !r.Envelopes[1].Complete {
		t.Fatal("vacation should be complete")
	}
	wantTarget(t, r.Envelopes[2], 0, fEUR(20000), false)
	if r.Envelopes[2].Complete {
		t.Fatal("laptop should not be complete")
	}

	takes := r.Envelopes[1].Targets[0].Takes
	if len(takes) != 2 || takes[0].AccountID != savings || !takes[0].Amount.Equal(fEUR(80000)) ||
		takes[1].AccountID != card || !takes[1].Amount.Equal(fEUR(20000)) {
		t.Fatalf("vacation EUR takes = %+v", takes)
	}

	wantAccount(t, r, card, fEUR(100000), fEUR(0))
	wantAccount(t, r, savings, fEUR(80000), fEUR(0))
	wantAccount(t, r, cash, fRSD(40000), fRSD(20000))
}

func TestFillCapLimitsASource(t *testing.T) {
	accounts := []FillAccount{fillAcc(1, fEUR(100000)), fillAcc(2, fEUR(100000))}
	envs := []FillEnvelope{{ID: 1, Targets: []money.Money{fEUR(50000)}, Sources: []FillSource{
		{AccountID: 1, Cap: capOf(fEUR(30000))}, {AccountID: 2},
	}}}
	r := ComputeFill(accounts, envs)
	wantTarget(t, r.Envelopes[0], 0, fEUR(50000), true)
	wantAccount(t, r, 1, fEUR(30000), fEUR(70000))
	wantAccount(t, r, 2, fEUR(20000), fEUR(80000))
}

func TestFillNegativeBalanceGivesNothing(t *testing.T) {
	accounts := []FillAccount{fillAcc(1, fEUR(-5000)), fillAcc(2, fEUR(1000))}
	envs := []FillEnvelope{{ID: 1, Targets: []money.Money{fEUR(3000)},
		Sources: []FillSource{{AccountID: 1}, {AccountID: 2}}}}
	r := ComputeFill(accounts, envs)
	wantTarget(t, r.Envelopes[0], 0, fEUR(1000), false)
	wantAccount(t, r, 1, fEUR(0), fEUR(0))
	wantAccount(t, r, 2, fEUR(1000), fEUR(0))
}

func TestFillInactiveAccountGivesNothing(t *testing.T) {
	accounts := []FillAccount{
		{ID: 1, Balance: fEUR(9000), Active: false}, fillAcc(2, fEUR(1000)),
	}
	envs := []FillEnvelope{{ID: 1, Targets: []money.Money{fEUR(3000)},
		Sources: []FillSource{{AccountID: 1}, {AccountID: 2}}}}
	r := ComputeFill(accounts, envs)
	wantTarget(t, r.Envelopes[0], 0, fEUR(1000), false)
	wantAccount(t, r, 1, fEUR(0), fEUR(9000))
}

func TestFillClosedEnvelopeTakesNothing(t *testing.T) {
	accounts := []FillAccount{fillAcc(1, fEUR(1000))}
	envs := []FillEnvelope{
		{ID: 1, Closed: true, Targets: []money.Money{fEUR(1000)}, Sources: []FillSource{{AccountID: 1}}},
		{ID: 2, Targets: []money.Money{fEUR(1000)}, Sources: []FillSource{{AccountID: 1}}},
	}
	r := ComputeFill(accounts, envs)
	wantTarget(t, r.Envelopes[0], 0, fEUR(0), false)
	wantTarget(t, r.Envelopes[1], 0, fEUR(1000), true)
	wantAccount(t, r, 1, fEUR(1000), fEUR(0))
}

func TestFillTargetWithoutSourceStaysEmpty(t *testing.T) {
	accounts := []FillAccount{fillAcc(1, fEUR(1000)), fillAcc(2, fRSD(5000))}
	envs := []FillEnvelope{{ID: 1, Targets: []money.Money{fEUR(500), fRSD(100)},
		Sources: []FillSource{{AccountID: 1}}}}
	r := ComputeFill(accounts, envs)
	wantTarget(t, r.Envelopes[0], 0, fEUR(500), true)
	wantTarget(t, r.Envelopes[0], 1, fRSD(0), false)
	if r.Envelopes[0].Complete {
		t.Fatal("envelope with an unfilled target is not complete")
	}
	wantAccount(t, r, 2, fRSD(0), fRSD(5000))
}

func TestFillIgnoresUnknownAndForeignCurrencySources(t *testing.T) {
	accounts := []FillAccount{fillAcc(1, fRSD(5000))}
	envs := []FillEnvelope{{ID: 1, Targets: []money.Money{fEUR(500)},
		Sources: []FillSource{{AccountID: 99}, {AccountID: 1}}}}
	r := ComputeFill(accounts, envs)
	wantTarget(t, r.Envelopes[0], 0, fEUR(0), false)
	wantAccount(t, r, 1, fRSD(0), fRSD(5000))
}

func TestFillKeepsPriorityOrderOfResult(t *testing.T) {
	accounts := []FillAccount{fillAcc(1, fEUR(100))}
	envs := []FillEnvelope{
		{ID: 7, Targets: []money.Money{fEUR(60)}, Sources: []FillSource{{AccountID: 1}}},
		{ID: 3, Targets: []money.Money{fEUR(60)}, Sources: []FillSource{{AccountID: 1}}},
	}
	r := ComputeFill(accounts, envs)
	if r.Envelopes[0].EnvelopeID != 7 || r.Envelopes[1].EnvelopeID != 3 {
		t.Fatalf("order = %d, %d", r.Envelopes[0].EnvelopeID, r.Envelopes[1].EnvelopeID)
	}
	wantTarget(t, r.Envelopes[0], 0, fEUR(60), true)
	wantTarget(t, r.Envelopes[1], 0, fEUR(40), false)
}
