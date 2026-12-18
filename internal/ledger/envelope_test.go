package ledger

import (
	"errors"
	"testing"

	"github.com/shopspring/decimal"
)

type envEnv struct {
	*moneyEnv
	envs Envelopes
}

func newEnvEnv(t *testing.T) *envEnv {
	t.Helper()
	e := newMoneyEnv(t)
	return &envEnv{moneyEnv: e, envs: Envelopes{DB: e.db}}
}

func (e *envEnv) account(t *testing.T, name, typ string, cur Currency, initial string) Account {
	t.Helper()
	a, err := (Accounts{DB: e.db}).Create(e.ctx, AccountInput{
		Name: name, Type: typ, CurrencyID: cur.ID, InitialBalance: dec(initial), IsActive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	return *a
}

func tgt(cur Currency, amount string) EnvelopeTargetInput {
	return EnvelopeTargetInput{CurrencyID: cur.ID, Amount: dec(amount)}
}

func src(a Account) EnvelopeSourceInput { return EnvelopeSourceInput{AccountID: a.ID} }

func (e *envEnv) create(t *testing.T, name string, targets []EnvelopeTargetInput, sources ...EnvelopeSourceInput) *Envelope {
	t.Helper()
	env, err := e.envs.Create(e.ctx, EnvelopeInput{Name: name, Targets: targets, Sources: sources})
	if err != nil {
		t.Fatal(err)
	}
	return env
}

func TestEnvelopeFilledFromLiveBalances(t *testing.T) {
	e := newEnvEnv(t) // usd account holds 100, jpy account 3000
	env := e.create(t, "Trip", []EnvelopeTargetInput{tgt(e.usd, "150"), tgt(e.jpy, "2000")},
		src(e.usdAcc), src(e.jpyAcc))

	got, err := e.envs.ByID(e.ctx, env.ID)
	if err != nil || got == nil {
		t.Fatalf("ByID = %v, %v", got, err)
	}
	if got.Complete || len(got.Targets) != 2 {
		t.Fatalf("envelope = %+v", got)
	}
	byCur := map[int64]EnvelopeTarget{}
	for _, tg := range got.Targets {
		byCur[tg.Amount.Unit().ID] = tg
	}
	if tg := byCur[e.usd.ID]; tg.Filled.String() != "100" || tg.Complete {
		t.Errorf("usd target = %+v", tg)
	}
	if tg := byCur[e.jpy.ID]; tg.Filled.String() != "2000" || !tg.Complete {
		t.Errorf("jpy target = %+v", tg)
	}

	// The fill follows the balance: income completes the usd target.
	e.tx(t, "income", e.usdAcc.ID, "50")
	got, _ = e.envs.ByID(e.ctx, env.ID)
	if !got.Complete {
		t.Errorf("after income the envelope should be complete: %+v", got.Targets)
	}
	// And an expense breaks it again.
	e.tx(t, "expense", e.jpyAcc.ID, "2500")
	got, _ = e.envs.ByID(e.ctx, env.ID)
	if got.Complete {
		t.Error("after the expense the envelope should not be complete")
	}
}

func TestEnvelopeListShowsUnassignedPerSourceAccount(t *testing.T) {
	e := newEnvEnv(t)
	e.create(t, "A", []EnvelopeTargetInput{tgt(e.usd, "30")}, src(e.usdAcc))
	list, err := e.envs.List(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Envelopes) != 1 || len(list.Accounts) != 1 {
		t.Fatalf("list = %+v", list)
	}
	a := list.Accounts[0]
	if a.Account.ID != e.usdAcc.ID || a.Assigned.String() != "30" || a.Unassigned.String() != "70" {
		t.Errorf("account = assigned %s unassigned %s", a.Assigned, a.Unassigned)
	}
}

func TestEnvelopePriorityAndReorder(t *testing.T) {
	e := newEnvEnv(t)
	a := e.create(t, "A", []EnvelopeTargetInput{tgt(e.usd, "80")}, src(e.usdAcc))
	b := e.create(t, "B", []EnvelopeTargetInput{tgt(e.usd, "80")}, src(e.usdAcc))
	if a.SortOrder >= b.SortOrder {
		t.Fatalf("order %d, %d", a.SortOrder, b.SortOrder)
	}
	list, _ := e.envs.List(e.ctx)
	if !list.Envelopes[0].Complete || list.Envelopes[1].Complete {
		t.Fatal("the first envelope should take its 80 and the second get 20")
	}
	if err := e.envs.Reorder(e.ctx, []int64{b.ID, a.ID}); err != nil {
		t.Fatal(err)
	}
	list, _ = e.envs.List(e.ctx)
	if list.Envelopes[0].ID != b.ID || !list.Envelopes[0].Complete || list.Envelopes[1].Complete {
		t.Fatalf("after reorder: %+v", list.Envelopes)
	}
}

func TestClosedEnvelopeTakesNothingUntilReopened(t *testing.T) {
	e := newEnvEnv(t)
	env := e.create(t, "A", []EnvelopeTargetInput{tgt(e.usd, "50")}, src(e.usdAcc))
	closed, err := e.envs.Close(e.ctx, env.ID)
	if err != nil || !closed.Closed || closed.Complete {
		t.Fatalf("closed = %+v, %v", closed, err)
	}
	list, _ := e.envs.List(e.ctx)
	if list.Accounts[0].Assigned.String() != "0" {
		t.Errorf("assigned = %s", list.Accounts[0].Assigned)
	}
	reopened, err := e.envs.Reopen(e.ctx, env.ID)
	if err != nil || reopened.Closed || !reopened.Complete {
		t.Fatalf("reopened = %+v, %v", reopened, err)
	}
}

func TestEnvelopeUpdateReplacesTargetsAndSources(t *testing.T) {
	e := newEnvEnv(t)
	env := e.create(t, "A", []EnvelopeTargetInput{tgt(e.usd, "50")}, src(e.usdAcc))
	got, err := e.envs.Update(e.ctx, env.ID, EnvelopeInput{
		Name: "B", Targets: []EnvelopeTargetInput{tgt(e.jpy, "100")}, Sources: []EnvelopeSourceInput{src(e.jpyAcc)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "B" || len(got.Targets) != 1 || got.Targets[0].Amount.Unit().ID != e.jpy.ID ||
		len(got.Sources) != 1 || got.Sources[0].AccountID != e.jpyAcc.ID {
		t.Fatalf("updated = %+v", got)
	}
	if missing, err := e.envs.Update(e.ctx, 999, EnvelopeInput{Name: "x"}); missing != nil || err != nil {
		t.Errorf("unknown id = %v, %v", missing, err)
	}
}

func TestEnvelopeDelete(t *testing.T) {
	e := newEnvEnv(t)
	env := e.create(t, "A", []EnvelopeTargetInput{tgt(e.usd, "50")}, src(e.usdAcc))
	if err := e.envs.Delete(e.ctx, env.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := e.envs.ByID(e.ctx, env.ID); got != nil {
		t.Fatal("still there")
	}
}

func TestEnvelopeTargetWithoutSourceAfterAccountDelete(t *testing.T) {
	e := newEnvEnv(t)
	spare := e.account(t, "spare", "cash", e.usd, "0")
	env := e.create(t, "A", []EnvelopeTargetInput{tgt(e.usd, "50")}, src(spare))
	if err := (Accounts{DB: e.db}).Delete(e.ctx, spare.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := e.envs.ByID(e.ctx, env.ID)
	if got == nil || len(got.Sources) != 0 || len(got.Targets) != 1 || got.Targets[0].Filled.IsPositive() {
		t.Fatalf("envelope = %+v", got)
	}
}

// rawAccount inserts an account of a type Accounts.Create refuses.
func (e *envEnv) rawAccount(t *testing.T, typ string, cur Currency) Account {
	t.Helper()
	e.exec(t, `INSERT INTO accounts (name, type, currency_id, initial_balance, is_active, sort_order)
		VALUES (?, ?, ?, 0, 1, 99)`, typ, typ, cur.ID)
	a, err := (Accounts{DB: e.db}).All(e.ctx, false, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range a {
		if x.Name == typ {
			return x
		}
	}
	t.Fatal("account not found")
	return Account{}
}

func TestEnvelopeRejectsInvalidInput(t *testing.T) {
	e := newEnvEnv(t)
	crypto := e.account(t, "wallet", "crypto", e.btc, "1")
	bank := e.account(t, "bank", "bank", e.usd, "10")
	debt := e.rawAccount(t, "debt", e.usd)
	card := e.rawAccount(t, "credit", e.usd)

	usd1 := []EnvelopeTargetInput{tgt(e.usd, "1")}
	srcs := func(a ...Account) []EnvelopeSourceInput {
		var out []EnvelopeSourceInput
		for _, x := range a {
			out = append(out, src(x))
		}
		return out
	}
	named := func(t []EnvelopeTargetInput, s []EnvelopeSourceInput) EnvelopeInput {
		return EnvelopeInput{Name: "x", Targets: t, Sources: s}
	}
	one := func(t EnvelopeTargetInput, a Account) EnvelopeInput { return named([]EnvelopeTargetInput{t}, srcs(a)) }
	capped := func(t EnvelopeTargetInput, a Account, c decimal.Decimal) EnvelopeInput {
		return named([]EnvelopeTargetInput{t}, []EnvelopeSourceInput{{AccountID: a.ID, Cap: &c}})
	}

	cases := map[string]struct {
		in   EnvelopeInput
		want error
	}{
		"no name":           {EnvelopeInput{Targets: usd1, Sources: srcs(bank)}, ErrEnvelopeName},
		"no targets":        {named(nil, srcs(bank)), ErrEnvelopeNoTargets},
		"zero amount":       {one(tgt(e.usd, "0"), bank), ErrEnvelopeAmount},
		"negative amount":   {one(tgt(e.usd, "-1"), bank), ErrEnvelopeAmount},
		"too many decimals": {one(tgt(e.jpy, "1.5"), e.jpyAcc), ErrEnvelopeAmount},
		"duplicate currency": {
			named([]EnvelopeTargetInput{tgt(e.usd, "1"), tgt(e.usd, "2")}, srcs(bank)), ErrEnvelopeDuplicateTarget,
		},
		"unknown currency": {
			one(EnvelopeTargetInput{CurrencyID: 999, Amount: dec("1")}, bank), ErrUnknownCurrency,
		},
		"unknown account":  {named(usd1, []EnvelopeSourceInput{{AccountID: 999}}), ErrUnknownAccount},
		"debt source":      {named(usd1, srcs(debt)), ErrEnvelopeSourceType},
		"credit source":    {named(usd1, srcs(card)), ErrEnvelopeSourceType},
		"duplicate source": {named(usd1, srcs(bank, bank)), ErrEnvelopeDuplicateSource},
		"target without source": {
			named([]EnvelopeTargetInput{tgt(e.usd, "1"), tgt(e.btc, "1")}, srcs(bank)), ErrEnvelopeTargetNoSource,
		},
		"source without target": {named(usd1, srcs(bank, crypto)), ErrEnvelopeSourceNoTarget},
		"zero cap":              {capped(tgt(e.usd, "1"), bank, decimal.Zero), ErrEnvelopeCap},
		"cap too precise":       {capped(tgt(e.jpy, "1"), e.jpyAcc, dec("0.5")), ErrEnvelopeCap},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := e.envs.Create(e.ctx, c.in); !errors.Is(err, c.want) {
				t.Fatalf("Create err = %v, want %v", err, c.want)
			}
		})
	}
	if list, _ := e.envs.List(e.ctx); len(list.Envelopes) != 0 {
		t.Fatalf("a refused envelope was stored: %+v", list.Envelopes)
	}
}

func TestEnvelopeAcceptsBankCashAndCryptoSources(t *testing.T) {
	e := newEnvEnv(t)
	bank := e.account(t, "bank", "bank", e.usd, "10")
	crypto := e.account(t, "wallet", "crypto", e.btc, "1")
	capUSD := dec("5")
	env := e.create(t, "x", []EnvelopeTargetInput{tgt(e.usd, "20"), tgt(e.btc, "1")},
		EnvelopeSourceInput{AccountID: bank.ID, Cap: &capUSD}, src(e.usdAcc), src(crypto))
	if len(env.Sources) != 3 || env.Sources[0].Cap == nil || env.Sources[0].Cap.String() != "5" {
		t.Fatalf("sources = %+v", env.Sources)
	}
}
