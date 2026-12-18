package seed

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/shopspring/decimal"

	"savvy-go/internal/automation"
	"savvy-go/internal/ledger"
	"savvy-go/internal/recurring"
	"savvy-go/internal/store"
)

type seedServices struct {
	txs       ledger.Transactions
	accts     ledger.Accounts
	debts     ledger.Debts
	cards     ledger.CreditCards
	cats      ledger.Categories
	tags      ledger.Tags
	budgets   ledger.Budgets
	envelopes ledger.Envelopes
	recur     recurring.Service
	auto      automation.Service
}

type seeder struct {
	seedServices
	ctx      context.Context
	db       store.DB
	now      time.Time
	start    time.Time
	end      time.Time
	rng      *rand.Rand
	expenses []expenseCand
	// queue holds the transactions addTx has not stored yet; see flush.
	queue []queuedTx
	// catNames is the name of each expense category, by id.
	catNames map[int64]string
	// children are the subcategories of each category, by the parent's id.
	children map[int64][]ledger.Category
}

type expenseCand struct {
	id      int64
	amount  float64
	catName string
	catID   *int64
}

func seedWorkspace(ctx context.Context, db store.DB, now time.Time, months int) (map[string]*ledger.Account, error) {
	start := startOfMonth(now.AddDate(0, -months, 0))
	s := &seeder{
		ctx:   ctx,
		db:    db,
		now:   now,
		start: start,
		end:   now,
		rng:   rand.New(rand.NewSource(rngSeed)),
		seedServices: seedServices{
			txs:       ledger.Transactions{DB: db},
			accts:     ledger.Accounts{DB: db},
			debts:     ledger.Debts{Accounts: ledger.Accounts{DB: db}, Transactions: ledger.Transactions{DB: db}},
			cards:     ledger.CreditCards{Accounts: ledger.Accounts{DB: db}},
			cats:      ledger.Categories{DB: db},
			tags:      ledger.Tags{DB: db},
			budgets:   ledger.Budgets{DB: db},
			envelopes: ledger.Envelopes{DB: db},
			recur: recurring.Service{DB: db, Ledger: func(d store.DB) recurring.Occurrences {
				return ledger.Templates{DB: d}
			}},
			auto: automation.Service{DB: db, Txs: ledger.Transactions{DB: db}},
		},
	}
	curs := ledger.Currencies{DB: db}
	usd, err := curs.ByCode(ctx, "USD")
	if err != nil || usd == nil {
		return nil, fmt.Errorf("USD currency missing")
	}
	eur, err := curs.ByCode(ctx, "EUR")
	if err != nil {
		return nil, err
	}
	accounts, err := s.createAccounts(usd, eur)
	if err != nil {
		return nil, err
	}
	expenses, err := s.cats.All(ctx, "expense")
	if err != nil {
		return nil, err
	}
	s.catNames = map[int64]string{}
	for _, c := range expenses {
		s.catNames[c.ID] = c.Name
	}
	incomes, err := s.cats.All(ctx, "income")
	if err != nil {
		return nil, err
	}
	tags, err := s.tags.All(ctx)
	if err != nil {
		return nil, err
	}
	phases := []struct {
		name string
		run  func() error
	}{
		{"transactions", func() error { return s.createTransactions(accounts, expenses, incomes, tags) }},
		{"split lines", s.seedSplitLines},
		{"rich transactions", func() error { return s.seedRich(accounts, expenses, incomes, tags) }},
		{"pending", func() error { return s.seedPending(accounts, expenses) }},
		{"budgets", func() error { return s.createBudgets(usd, expenses, tags) }},
		{"envelopes", func() error { return s.createEnvelopes(accounts, usd, eur) }},
		{"recurring", func() error { return s.createRecurring(accounts, expenses, incomes) }},
		{"automation", func() error { return s.createAutomation(tags) }},
	}
	for _, p := range phases {
		err := timed("seed "+p.name, func() error {
			if err := p.run(); err != nil {
				return err
			}
			return s.flush()
		})
		if err != nil {
			return nil, err
		}
	}
	return accounts, nil
}

// accountSpec describes one demo account; the debt fields are empty for the others.
type accountSpec struct {
	key, name, typ string
	cur            *ledger.Currency
	bal            float64
	debtType       string
	target         *float64
	due            *string
	counter, desc  string
	card           *ledger.CardInput
}

func (s *seeder) accountSpecs(usd, eur *ledger.Currency) []accountSpec {
	mortgageDue := s.now.AddDate(25, 0, 0).Format("2006-01-02")
	loanDue := s.now.AddDate(0, 4, 0).Format("2006-01-02")
	cardAmt, mortgageAmt, loanAmt := 2400.00, 285000.00, 1200.00

	specs := []accountSpec{
		{key: "checking", name: "Chase Checking", typ: "bank", cur: usd, bal: 8200},
		{key: "cash", name: "Cash Wallet", typ: "cash", cur: usd, bal: 340},
		{key: "savings", name: "Ally Savings", typ: "bank", cur: usd, bal: 24500},
		{key: "crypto", name: "Coinbase Portfolio", typ: "crypto", cur: usd, bal: 6300},
	}
	if eur != nil {
		specs = append(specs, accountSpec{key: "eur", name: "Revolut EUR", typ: "bank", cur: eur, bal: 1850})
	}
	return append(specs,
		// A credit card is an account that starts below zero. Its statement closed
		// 12 days ago, so what it owed then is waiting for its payment.
		accountSpec{
			key: "credit", name: "Amex Gold Card", typ: "credit", cur: usd, bal: -cardAmt,
			card: &ledger.CardInput{
				Limit: decimal.NewFromInt(15000), StatementDay: s.now.AddDate(0, 0, -12).Day(), GraceDays: 25,
			},
		},
		accountSpec{
			key: "mortgage", name: "Home Mortgage", typ: "debt", cur: usd, debtType: "i_owe", target: &mortgageAmt,
			due: &mortgageDue, counter: "Wells Fargo Home Mortgage", desc: "30-year fixed mortgage",
		},
		accountSpec{
			key: "loan_out", name: "Loan to Michael", typ: "debt", cur: usd, debtType: "owed_to_me", target: &loanAmt,
			due: &loanDue, counter: "Michael Chen", desc: "Helped with moving costs",
		},
	)
}

func (s *seeder) createAccounts(usd *ledger.Currency, eur *ledger.Currency) (map[string]*ledger.Account, error) {
	out := map[string]*ledger.Account{}
	for _, sp := range s.accountSpecs(usd, eur) {
		if sp.debtType != "" {
			d, err := s.debts.Create(s.ctx, ledger.DebtInput{
				Name: sp.name, Direction: sp.debtType, CurrencyID: sp.cur.ID, Amount: decimal.NewFromFloat(*sp.target),
				DueDate: sp.due, Counterparty: strPtr(sp.counter), Description: strPtr(sp.desc),
			})
			if err != nil {
				return nil, fmt.Errorf("debt %s: %w", sp.name, err)
			}
			out[sp.key] = &d.Account
			continue
		}
		if sp.card != nil {
			c, err := s.cards.Create(s.ctx, ledger.NewCard{
				Name: sp.name, CurrencyID: sp.cur.ID, InitialBalance: decimal.NewFromFloat(sp.bal), IsActive: true,
				Terms: *sp.card,
			})
			if err != nil {
				return nil, fmt.Errorf("credit card %s: %w", sp.name, err)
			}
			out[sp.key] = &c.Account
			continue
		}
		created, err := s.accts.Create(s.ctx, ledger.AccountInput{
			Name: sp.name, Type: sp.typ, CurrencyID: sp.cur.ID,
			InitialBalance: decimal.NewFromFloat(sp.bal), IsActive: true,
		})
		if err != nil {
			return nil, fmt.Errorf("account %s: %w", sp.name, err)
		}
		out[sp.key] = created
	}
	return out, nil
}

func (s *seeder) createTransactions(
	accounts map[string]*ledger.Account,
	expenses, incomes []ledger.Category,
	tags []ledger.Tag,
) error {
	if err := s.seedIncome(accounts, incomes); err != nil {
		return err
	}
	if err := s.seedFixedExpenses(accounts, expenses); err != nil {
		return err
	}
	if err := s.seedVariableExpenses(accounts, expenses, tags); err != nil {
		return err
	}
	// The split payments are stored at once, so what was queued goes first.
	if err := s.flush(); err != nil {
		return err
	}
	if err := s.seedSplitPayments(accounts, expenses); err != nil {
		return err
	}
	return s.seedTransfersDebt(accounts)
}
