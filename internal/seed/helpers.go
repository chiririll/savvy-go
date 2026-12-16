package seed

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	ledgerrepo "savvy-go/internal/db/repo/ledger"
	"savvy-go/internal/ledger"
)

type txDestination struct {
	accountID int64
	amount    *float64 // nil uses the exchange rate for a transfer
}

func (s *seeder) addTx(
	typ string,
	accountID int64,
	catID *int64,
	amount float64,
	desc string,
	date time.Time,
	dest *txDestination,
	tagIDs []int64,
) error {
	if !s.inRange(date) {
		return nil
	}
	d := date.Format("2006-01-02")
	if d > s.now.Format("2006-01-02") {
		return nil
	}
	status := "confirmed"
	in, err := s.input(typ, accountID, catID, amount, dest)
	if err != nil {
		return fmt.Errorf("%s %s: %w", typ, desc, err)
	}
	in.Description, in.Date, in.Status, in.TagIDs = &desc, &d, &status, tagIDs
	q := queuedTx{in: in, debt: strings.HasPrefix(typ, "debt_")}
	if typ == "expense" && amount >= 2 {
		name := ""
		if catID != nil {
			name = s.catNames[*catID]
		}
		q.cand = &expenseCand{amount: amount, catName: name, catID: catID}
	}
	s.queue = append(s.queue, q)
	if len(s.queue) >= flushEvery {
		return s.flush()
	}
	return nil
}

// input builds the payments (and the line, for an income or expense) of a
// transaction of the old flat kind: an amount on an account and, for a
// transfer or a debt, the account it went to.
func (s *seeder) input(typ string, accountID int64, catID *int64, amount float64, dest *txDestination) (ledger.TxInput, error) {
	value := decimal.NewFromFloat(amount)
	switch typ {
	case "income", "expense":
		paid := value
		if typ == "expense" {
			paid = value.Neg()
		}
		return ledger.TxInput{
			Type:     typ,
			Payments: []ledger.PaymentInput{{AccountID: accountID, Amount: &paid}},
			Lines:    []ledger.LineInput{{CategoryID: catID, Amount: value}},
		}, nil
	case "transfer":
		if dest == nil {
			return ledger.TxInput{}, fmt.Errorf("a transfer needs a destination")
		}
		if dest.amount == nil {
			return s.txs.ConvertedTransfer(s.ctx, accountID, dest.accountID, value)
		}
		out, in := value.Neg(), decimal.NewFromFloat(*dest.amount)
		return ledger.TxInput{Type: typ, Payments: []ledger.PaymentInput{
			{AccountID: accountID, Amount: &out}, {AccountID: dest.accountID, Amount: &in},
		}}, nil
	}
	// A debt transaction: lending and paying add to the debt account and take
	// from the ordinary one; borrowing and collecting do the reverse.
	if dest == nil {
		return ledger.TxInput{}, fmt.Errorf("a debt transaction needs the debt")
	}
	onDebt, onAccount := value, value.Neg()
	if typ == "debt_borrow" || typ == "debt_collection" {
		onDebt, onAccount = value.Neg(), value
	}
	return ledger.TxInput{Type: typ, Payments: []ledger.PaymentInput{
		{AccountID: accountID, Amount: &onAccount}, {AccountID: dest.accountID, Amount: &onDebt},
	}}, nil
}

func (s *seeder) countTx() int {
	return ledgerrepo.Repo{DB: s.db}.CountTransactions(s.ctx)
}

func (s *seeder) inRange(d time.Time) bool {
	day := d.Format("2006-01-02")
	return day >= s.start.Format("2006-01-02") && day <= s.end.Format("2006-01-02")
}

func (s *seeder) mtRand(lo, hi int) int {
	if hi < lo {
		lo, hi = hi, lo
	}
	return lo + s.rng.Intn(hi-lo+1)
}

func (s *seeder) merchantFor(category string) string {
	list := merchants[category]
	if len(list) == 0 {
		return "General Store"
	}
	return list[s.rng.Intn(len(list))]
}

func catByName(cats []ledger.Category, name string) *ledger.Category {
	for i := range cats {
		if cats[i].Name == name {
			return &cats[i]
		}
	}
	return nil
}

func tagByName(tags []ledger.Tag, name string) *ledger.Tag {
	for i := range tags {
		if tags[i].Name == name {
			return &tags[i]
		}
	}
	return nil
}

func strPtr(s string) *string { return &s }

func inList(v string, opts ...string) bool {
	for _, o := range opts {
		if v == o {
			return true
		}
	}
	return false
}

// flushEvery is how many queued transactions are stored at once.
const flushEvery = 2000

// queuedTx is a transaction addTx has accepted but not stored yet.
type queuedTx struct {
	in   ledger.TxInput
	debt bool
	cand *expenseCand // set for an expense that may be split into lines later
}

// flush stores the queued transactions, in the order they were added, in one
// database transaction per run of the same kind. Nothing else may add or read
// transactions between addTx and flush, so every step that does calls it first.
func (s *seeder) flush() error {
	queue := s.queue
	s.queue = nil
	for start := 0; start < len(queue); {
		end := start
		for end < len(queue) && queue[end].debt == queue[start].debt {
			end++
		}
		txs := s.txs
		if queue[start].debt {
			txs = txs.As(ledger.ReasonDebt)
		}
		batch := make([]ledger.TxInput, 0, end-start)
		for _, q := range queue[start:end] {
			batch = append(batch, q.in)
		}
		ids, err := txs.AddMany(s.ctx, batch)
		if err != nil {
			return fmt.Errorf("seed transactions: %w", err)
		}
		for i, q := range queue[start:end] {
			if q.cand != nil {
				q.cand.id = ids[i]
				s.expenses = append(s.expenses, *q.cand)
			}
		}
		start = end
	}
	return nil
}
