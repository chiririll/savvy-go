package reports

import (
	"maps"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	ledgerrepo "savvy-go/internal/db/repo/ledger"
	reportdb "savvy-go/internal/db/reports"
	"savvy-go/internal/ledger"
	"savvy-go/internal/money"
)

// flowTx is an income or an expense of amount on an account: one payment (signed
// by the type) and one line in the category, none when nil.
func flowTx(typ string, account int64, category *int64, amount decimal.Decimal) ledger.TxInput {
	paid := amount
	if typ == "expense" {
		paid = amount.Neg()
	}
	return ledger.TxInput{
		Type:     typ,
		Payments: []ledger.PaymentInput{{AccountID: account, Amount: &paid}},
		Lines:    []ledger.LineInput{{CategoryID: category, Amount: amount}},
	}
}

// at dates a transaction input.
func at(in ledger.TxInput, date string) ledger.TxInput {
	in.Date = &date
	return in
}

func TestFlowAttribution(t *testing.T) {
	base := money.Unit{ID: 1, Decimals: 2}
	q := report{unit: base}

	line := func(id int64, s string) reportdb.FlowLine {
		return reportdb.FlowLine{Category: reportdb.FlowCategory{ID: id}, AmountBase: dec(s)}
	}
	payment := func(id int64, s string) reportdb.FlowPayment {
		return reportdb.FlowPayment{Account: reportdb.FlowAccount{ID: id}, Minor: int64(dec(s).Sign()), Base: dec(s)}
	}
	for _, tt := range []struct {
		name     string
		kind     FlowNodeKind
		lines    []reportdb.FlowLine
		payments []reportdb.FlowPayment
		want     map[[2]int64]int64
	}{
		{"one payment with change and uncategorised", FlowExpense, []reportdb.FlowLine{line(5, "25"), line(0, "10")},
			[]reportdb.FlowPayment{payment(1, "-40"), payment(2, "5")}, map[[2]int64]int64{{5, 1}: 2500, {0, 1}: 1000}},
		{"only matching payment rounds to zero", FlowExpense, []reportdb.FlowLine{line(5, "1")},
			[]reportdb.FlowPayment{payment(1, "-0.004"), payment(2, "1")}, map[[2]int64]int64{{5, 1}: 100}},
		{"one line several payments", FlowIncome, []reportdb.FlowLine{line(5, "10")},
			[]reportdb.FlowPayment{payment(1, "6"), payment(2, "4")}, map[[2]int64]int64{{5, 1}: 600, {5, 2}: 400}},
		{"several of both in base", FlowExpense, []reportdb.FlowLine{line(5, "1.25"), line(6, "0.75")},
			[]reportdb.FlowPayment{payment(1, "-0.50"), payment(2, "-1.50")}, map[[2]int64]int64{{5, 1}: 31, {5, 2}: 94, {6, 1}: 19, {6, 2}: 56}},
		{"rounding conserves a line", FlowIncome, []reportdb.FlowLine{line(5, "0.01")},
			[]reportdb.FlowPayment{payment(1, "0.01"), payment(2, "0.01"), payment(3, "0.01")}, map[[2]int64]int64{{5, 2}: 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := map[[2]int64]int64{}
			for _, row := range q.attribute(tt.kind, reportdb.FlowTransaction{Lines: tt.lines, Payments: tt.payments}) {
				got[[2]int64{row.category.ID, row.account.ID}] += row.amount.Minor()
			}
			if !maps.Equal(got, tt.want) {
				t.Fatalf("attribution = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMoneyFlowThroughAccounts(t *testing.T) {
	e := newMoneyEnv(t)
	accounts := ledger.Accounts{DB: e.db}
	account := func(name string, currencyID int64) int64 {
		t.Helper()
		a, err := accounts.Create(e.ctx, ledger.AccountInput{Name: name, Type: "cash", CurrencyID: currencyID, IsActive: true})
		if err != nil {
			t.Fatal(err)
		}
		return a.ID
	}
	cats := ledger.Categories{DB: e.db}
	category := func(name, kind string, parent *int64) int64 {
		t.Helper()
		c, err := cats.Create(e.ctx, ledger.Category{Name: name, Type: kind, ParentID: parent})
		if err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	eur, err := (ledger.Currencies{DB: e.db}).Create(e.ctx, ledger.Currency{Code: "EUR", Name: "Euro", Symbol: "€", Decimals: 2, Rate: dec("1.2")})
	if err != nil {
		t.Fatal(err)
	}
	card, cash, savings := account("Card", e.usd.ID), account("Cash", e.usd.ID), account("Savings", eur.ID)
	salary, freelance := category("Salary", "income", nil), category("Freelance", "income", nil)
	rent, groceries, cafe := category("Rent", "expense", nil), category("Groceries", "expense", nil), category("Cafe", "expense", nil)
	fruit := category("Fruit", "expense", &groceries)
	for _, tx := range []ledger.TxInput{
		flowTx("income", card, &salary, dec("2000")), flowTx("income", cash, &freelance, dec("500")),
		flowTx("expense", card, &rent, dec("800")), flowTx("expense", card, &groceries, dec("300")),
		flowTx("expense", cash, &fruit, dec("150")), flowTx("expense", cash, &cafe, dec("100")),
		{Type: "transfer", Payments: []ledger.PaymentInput{{AccountID: card, Amount: ptrTo(dec("-600"))},
			{AccountID: savings, Amount: ptrTo(dec("500"))}}},
	} {
		if _, err := e.txs.Create(e.ctx, at(tx, "2024-01-15")); err != nil {
			t.Fatal(err)
		}
	}
	got := (Service{DB: e.db}).MoneyFlow(e.ctx, janRange)
	checkFlowLinks(t, got, map[[2]string]string{
		{"Salary", "Card"}: "2000", {"Freelance", "Cash"}: "500", {"Card", "Savings"}: "600",
		{"Card", "Rent"}: "800", {"Card", "Groceries"}: "300", {"Cash", "Groceries"}: "150", {"Cash", "Cafe"}: "100",
		{"Card", "__kept__"}: "300", {"Cash", "__kept__"}: "250", {"Savings", "__kept__"}: "600",
	})
	checkFlowCurrencies(t, got.Nodes, map[string]string{"Card": "USD", "Cash": "USD", "Savings": "EUR"})

	if !got.HasActivity || got.Totals.Income.String() != "2500" || got.Totals.Expenses.String() != "1350" ||
		got.Totals.Savings.String() != "1150" || got.Totals.Transferred.String() != "600" {
		t.Fatalf("wrong totals or activity: %+v", got)
	}
}

func TestMoneyFlowCountsUndrawnTransfers(t *testing.T) {
	for _, tc := range []struct{ name, typ string }{
		{"cross-space", "transfer_in"},
		{"service endpoint", "transfer"},
		{"extra payment", "transfer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newMoneyEnv(t)
			repo := ledgerrepo.Repo{DB: e.db}
			id, err := repo.InsertTransaction(e.ctx, ledgerrepo.TxFields{Type: tc.typ, Date: ptrTo("2024-01-15")}, time.Now().UTC())
			if err != nil {
				t.Fatal(err)
			}
			usd := money.Unit{ID: e.usd.ID, Decimals: 2}
			jpy := money.Unit{ID: e.jpy.ID}
			var payments []ledgerrepo.PaymentFields
			switch tc.name {
			case "service endpoint":
				space, err := (ledger.Accounts{DB: e.db}).SpaceAccount(e.ctx, e.usd.ID)
				if err != nil {
					t.Fatal(err)
				}
				payments = []ledgerrepo.PaymentFields{
					{AccountID: e.usdAcc.ID, Amount: money.FromDecimal(dec("-1"), usd)},
					{AccountID: space, Amount: money.FromDecimal(dec("1"), usd)},
				}
			case "extra payment":
				payments = []ledgerrepo.PaymentFields{
					{AccountID: e.usdAcc.ID, Amount: money.FromDecimal(dec("-1"), usd)},
					{AccountID: e.jpyAcc.ID, Amount: money.FromDecimal(dec("50"), jpy)},
					{AccountID: e.btcAcc.ID, Amount: money.FromDecimal(dec("0.00001"), money.Unit{ID: e.btc.ID, Decimals: 8})},
				}
			}
			if err := repo.ReplacePayments(e.ctx, id, payments); err != nil {
				t.Fatal(err)
			}
			got := (Service{DB: e.db}).MoneyFlow(e.ctx, janRange)
			if !got.HasActivity || len(got.Links) != 0 || !got.Totals.Transferred.IsZero() {
				t.Fatalf("want activity without links or transferred amount, got %+v", got)
			}
		})
	}
}

func TestMoneyFlowSubtractsTransferFeesBeforeRounding(t *testing.T) {
	e := newMoneyEnv(t)
	feeCurrency, err := (ledger.Currencies{DB: e.db}).Create(e.ctx, ledger.Currency{
		Code: "EUR", Name: "Euro", Symbol: "€", Decimals: 2, Rate: dec("0.4"),
	})
	if err != nil {
		t.Fatal(err)
	}
	target, err := (ledger.Accounts{DB: e.db}).Create(e.ctx, ledger.AccountInput{
		Name: "eur", Type: "cash", CurrencyID: feeCurrency.ID, IsActive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	tx := ledger.TxInput{
		Type: "transfer",
		Payments: []ledger.PaymentInput{
			{AccountID: e.usdAcc.ID, Amount: ptrTo(dec("-0.02"))},
			{AccountID: target.ID, Amount: ptrTo(dec("0.04"))},
		},
		Lines: []ledger.LineInput{
			{CurrencyID: feeCurrency.ID, Amount: dec("0.01")},
			{CurrencyID: feeCurrency.ID, Amount: dec("0.01")},
		},
	}
	if _, err := e.txs.Create(e.ctx, at(tx, "2024-01-15")); err != nil {
		t.Fatal(err)
	}
	got := (Service{DB: e.db}).MoneyFlow(e.ctx, janRange)
	// The two $0.004 fees leave $0.012 of the source debit. Rounding the fees
	// separately or using the $0.016 destination credit would give $0.02.
	if got.Totals.Transferred.Minor() != 1 {
		t.Fatalf("transferred = %s, want 0.01", got.Totals.Transferred)
	}
	checkFlowLinks(t, got, map[[2]string]string{
		{"__from_balance__", "usd"}: "0.01", {"usd", "eur"}: "0.01", {"eur", "__kept__"}: "0.01",
	})
}

func TestMoneyFlowConvertsSplitPayments(t *testing.T) {
	e := newMoneyEnv(t)
	cats := ledger.Categories{DB: e.db}
	food, err := cats.Create(e.ctx, ledger.Category{Name: "Food", Type: "expense"})
	if err != nil {
		t.Fatal(err)
	}
	in := ledger.TxInput{
		Type: "expense",
		Payments: []ledger.PaymentInput{
			{AccountID: e.usdAcc.ID, Amount: ptrTo(dec("-3"))},
			{AccountID: e.jpyAcc.ID, Amount: ptrTo(dec("-100"))}, // 1 USD
		},
		Lines: []ledger.LineInput{
			{CategoryID: &food.ID, CurrencyID: e.jpy.ID, Amount: dec("200")}, // 2 USD
			{CurrencyID: e.usd.ID, Amount: dec("2")},
		},
	}
	if _, err := e.txs.Create(e.ctx, at(in, "2024-01-15")); err != nil {
		t.Fatal(err)
	}
	got := (Service{DB: e.db}).MoneyFlow(e.ctx, janRange)
	checkFlowLinks(t, got, map[[2]string]string{
		{"__from_balance__", "usd"}: "3", {"__from_balance__", "jpy"}: "1",
		{"usd", "Food"}: "1.5", {"jpy", "Food"}: "0.5",
		{"usd", "__uncategorised__"}: "1.5", {"jpy", "__uncategorised__"}: "0.5",
	})
	checkFlowCurrencies(t, got.Nodes, map[string]string{"usd": "USD", "jpy": "JPY"})
	if got.Totals.Expenses.String() != "4" || got.Currency != "USD" {
		t.Fatalf("wrong base currency expenses: %+v", got)
	}
}

func TestMoneyFlowDeficit(t *testing.T) {
	for _, tc := range []struct{ name, income, deficit string }{{"expense only", "0", "25"}, {"deficit", "10", "15"}} {
		t.Run(tc.name, func(t *testing.T) {
			e := newMoneyEnv(t)
			e.tx(t, "expense", e.usdAcc.ID, "25")
			want := map[[2]string]string{{"usd", "__uncategorised__"}: "25", {"__from_balance__", "usd"}: tc.deficit}
			if tc.income != "0" {
				e.tx(t, "income", e.usdAcc.ID, tc.income)
				want[[2]string{"__uncategorised__\u200b", "usd"}] = tc.income
			}
			got := (Service{DB: e.db}).MoneyFlow(e.ctx, janRange)
			checkFlowLinks(t, got, want)
			if got.Totals.Savings.String() != "-"+tc.deficit || !got.HasActivity {
				t.Fatalf("wrong deficit: %+v", got)
			}
		})
	}
}

func TestMoneyFlowNetsAndBreaksCycles(t *testing.T) {
	e := newMoneyEnv(t)
	accounts := ledger.Accounts{DB: e.db}
	create := func(name string) int64 {
		t.Helper()
		a, err := accounts.Create(e.ctx, ledger.AccountInput{Name: name, Type: "cash", CurrencyID: e.usd.ID, IsActive: true})
		if err != nil {
			t.Fatal(err)
		}
		return a.ID
	}
	a, b, c := create("A"), create("B"), create("C")
	post := func(from, to int64, amount string) {
		t.Helper()
		_, err := e.txs.Create(e.ctx, at(ledger.TxInput{Type: "transfer", Payments: []ledger.PaymentInput{
			{AccountID: from, Amount: ptrTo(dec(amount).Neg())}, {AccountID: to, Amount: ptrTo(dec(amount))},
		}}, "2024-01-15"))
		if err != nil {
			t.Fatal(err)
		}
	}
	s := Service{DB: e.db}
	if empty := s.MoneyFlow(e.ctx, janRange); empty.HasActivity || len(empty.Links) != 0 {
		t.Fatalf("not empty: %+v", empty)
	}
	post(a, b, "2")
	post(b, a, "2")
	if netted := s.MoneyFlow(e.ctx, janRange); !netted.HasActivity || len(netted.Nodes) != 0 || len(netted.Links) != 0 {
		t.Fatalf("wrong fully netted graph: %+v", netted)
	}
	post(a, b, "10")
	post(b, a, "2")
	post(b, c, "8")
	post(c, a, "3")
	got := s.MoneyFlow(e.ctx, janRange)
	checkFlowLinks(t, got, map[[2]string]string{{"A", "B"}: "8", {"B", "C"}: "8", {"__from_balance__", "A"}: "8", {"C", "__kept__"}: "8"})
	if got.Totals.Transferred.String() != "16" || !got.Totals.Savings.IsZero() {
		t.Fatalf("wrong transfer totals: %+v", got.Totals)
	}
}

func checkFlowCurrencies(t *testing.T, nodes []FlowNode, want map[string]string) {
	t.Helper()
	got := map[string]string{}
	for _, node := range nodes {
		if account, ok := node.Entity.(FlowAccountRef); ok {
			got[node.Name] = account.CurrencyCode
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("account currencies = %v, want %v", got, want)
	}
}

func checkFlowLinks(t *testing.T, flow MoneyFlowReport, want map[[2]string]string) {
	t.Helper()
	got := map[[2]string]string{}
	net := map[string]int64{}
	for _, l := range flow.Links {
		got[[2]string{l.Source, l.Target}] = l.Value.String()
		net[l.Target] += l.Value.Minor()
		net[l.Source] -= l.Value.Minor()
	}
	if !maps.Equal(got, want) || len(got) != len(flow.Links) {
		t.Fatalf("links = %v, want %v", got, want)
	}
	names := map[string]bool{}
	for _, n := range flow.Nodes {
		if names[n.Name] {
			t.Errorf("duplicate node name %q", n.Name)
		}
		names[n.Name] = true
		switch n.Kind {
		case FlowAccount:
			if account, ok := n.Entity.(FlowAccountRef); !ok || account.ID == 0 || net[n.Name] != 0 {
				t.Errorf("invalid account node: %+v, net %d", n, net[n.Name])
			}
		case FlowIncome, FlowExpense:
			if _, ok := n.Entity.(FlowCategoryRef); !ok {
				t.Errorf("invalid category node: %+v", n)
			}
		default:
			if n.Entity != nil {
				t.Errorf("synthetic node has an entity: %+v", n)
			}
		}
	}
	for _, l := range flow.Links {
		if !names[l.Source] || !names[l.Target] || !l.Value.IsPositive() {
			t.Errorf("invalid link %+v", l)
		}
	}
}
