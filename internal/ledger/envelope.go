package ledger

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	repo "savvy-go/internal/db/repo/ledger"
	"savvy-go/internal/money"
	"savvy-go/internal/store"
)

var (
	ErrEnvelopeName            = errors.New("an envelope needs a name")
	ErrEnvelopeNoTargets       = errors.New("an envelope needs at least one target")
	ErrEnvelopeAmount          = errors.New("a target must be positive and have no more decimals than its currency")
	ErrEnvelopeDuplicateTarget = errors.New("an envelope has at most one target per currency")
	ErrEnvelopeSourceType      = errors.New("only bank, cash and crypto accounts can be a source")
	ErrEnvelopeDuplicateSource = errors.New("an account can be a source of an envelope only once")
	ErrEnvelopeTargetNoSource  = errors.New("a target needs a source account in its currency")
	ErrEnvelopeSourceNoTarget  = errors.New("a source account is in a currency with no target")
	ErrEnvelopeCap             = errors.New("a cap must be positive and have no more decimals than the account currency")
)

// envelopeSourceTypes are the account types whose money an envelope may mark.
var envelopeSourceTypes = map[string]bool{"bank": true, "cash": true, "crypto": true}

// EnvelopeTarget is an amount an envelope wants in one currency and what the
// accounts cover of it now.
type EnvelopeTarget struct {
	Amount   money.Money
	Filled   money.Money
	Complete bool
	// Takes is where Filled came from, in source order.
	Takes []SourceTake
}

// EnvelopeSource is an account an envelope may take from; Cap is in the
// account's currency.
type EnvelopeSource struct {
	AccountID int64
	Cap       *money.Money
}

// Envelope marks account money for a purpose. The fill is computed from the
// current balances on every read, never stored.
type Envelope struct {
	ID        int64
	Name      string
	SortOrder int64
	Closed    bool
	ClosedAt  *time.Time
	Targets   []EnvelopeTarget
	Sources   []EnvelopeSource
	// Complete: every target is filled. A closed envelope never is.
	Complete bool
}

// EnvelopeAccount is a source account with how its balance is split.
type EnvelopeAccount struct {
	Account    Account
	Assigned   money.Money
	Unassigned money.Money
}

// EnvelopeList is the envelopes in priority order and the accounts they use.
type EnvelopeList struct {
	Envelopes []Envelope
	Accounts  []EnvelopeAccount
}

type EnvelopeTargetInput struct {
	CurrencyID int64
	Amount     decimal.Decimal
}

type EnvelopeSourceInput struct {
	AccountID int64
	// Cap limits what is taken from the account; nil means no limit.
	Cap *decimal.Decimal
}

// EnvelopeInput is a whole envelope: on update, targets and sources replace
// the stored ones. Sources are in the order they are tried.
type EnvelopeInput struct {
	Name    string
	Targets []EnvelopeTargetInput
	Sources []EnvelopeSourceInput
}

type Envelopes struct{ DB store.DB }

func (s Envelopes) repo() repo.Repo { return repo.Repo{DB: s.DB} }

// List returns the envelopes in priority order with their fill, and the
// accounts they take from with the balance split.
func (s Envelopes) List(ctx context.Context) (EnvelopeList, error) {
	stored, err := s.repo().Envelopes(ctx, nil)
	if err != nil {
		return EnvelopeList{}, err
	}
	accounts, err := (Accounts{DB: s.DB}).All(ctx, false, true)
	if err != nil {
		return EnvelopeList{}, err
	}

	fillAccounts := make([]FillAccount, 0, len(accounts))
	byID := make(map[int64]Account, len(accounts))
	for _, a := range accounts {
		if !envelopeSourceTypes[a.Type] {
			continue
		}
		byID[a.ID] = a
		fillAccounts = append(fillAccounts, FillAccount{ID: a.ID, Balance: a.Balance, Active: a.IsActive})
	}
	fillEnvs := make([]FillEnvelope, len(stored))
	for i, e := range stored {
		fillEnvs[i] = FillEnvelope{ID: e.ID, Closed: e.ClosedAt != nil, Targets: e.Targets}
		for _, src := range e.Sources {
			fs := FillSource{AccountID: src.AccountID}
			if a, ok := byID[src.AccountID]; ok && src.Cap != nil {
				c := money.New(*src.Cap, a.Balance.Unit())
				fs.Cap = &c
			}
			fillEnvs[i].Sources = append(fillEnvs[i].Sources, fs)
		}
	}
	fill := ComputeFill(fillAccounts, fillEnvs)

	out := EnvelopeList{Envelopes: make([]Envelope, len(stored))}
	used := map[int64]bool{}
	for i, e := range stored {
		env := Envelope{
			ID: e.ID, Name: e.Name, SortOrder: e.SortOrder, ClosedAt: e.ClosedAt, Closed: e.ClosedAt != nil,
			Complete: fill.Envelopes[i].Complete,
		}
		for _, tf := range fill.Envelopes[i].Targets {
			env.Targets = append(env.Targets, EnvelopeTarget{
				Amount: tf.Target, Filled: tf.Filled, Complete: tf.Complete, Takes: tf.Takes,
			})
		}
		for _, src := range e.Sources {
			es := EnvelopeSource{AccountID: src.AccountID}
			if a, ok := byID[src.AccountID]; ok && src.Cap != nil {
				c := money.New(*src.Cap, a.Balance.Unit())
				es.Cap = &c
			}
			env.Sources = append(env.Sources, es)
			used[src.AccountID] = true
		}
		out.Envelopes[i] = env
	}
	for _, a := range accounts {
		if f, ok := fill.Accounts[a.ID]; ok && used[a.ID] {
			out.Accounts = append(out.Accounts, EnvelopeAccount{Account: a, Assigned: f.Assigned, Unassigned: f.Unassigned})
		}
	}
	return out, nil
}

// ByID is one envelope with its fill; nil when it does not exist. The fill
// depends on the envelopes above it, so it is worked out for all of them.
func (s Envelopes) ByID(ctx context.Context, id int64) (*Envelope, error) {
	list, err := s.List(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list.Envelopes {
		if list.Envelopes[i].ID == id {
			return &list.Envelopes[i], nil
		}
	}
	return nil, nil
}

// Create adds an envelope at the end of the priority order.
func (s Envelopes) Create(ctx context.Context, in EnvelopeInput) (*Envelope, error) {
	var id int64
	err := store.Tx(ctx, s.DB, func(tx store.DB) error {
		r := repo.Repo{DB: tx}
		targets, sources, err := validateEnvelope(ctx, r, in)
		if err != nil {
			return err
		}
		order, err := r.NextEnvelopeOrder(ctx)
		if err != nil {
			return err
		}
		if id, err = r.InsertEnvelope(ctx, strings.TrimSpace(in.Name), order, time.Now().UTC()); err != nil {
			return err
		}
		return replaceEnvelopeParts(ctx, r, id, targets, sources)
	})
	if err != nil {
		return nil, err
	}
	return s.ByID(ctx, id)
}

// Update saves an envelope; targets and sources replace the stored ones. A
// missing envelope is (nil, nil).
func (s Envelopes) Update(ctx context.Context, id int64, in EnvelopeInput) (*Envelope, error) {
	found := true
	err := store.Tx(ctx, s.DB, func(tx store.DB) error {
		r := repo.Repo{DB: tx}
		cur, err := r.Envelopes(ctx, &id)
		if err != nil {
			return err
		}
		if len(cur) == 0 {
			found = false
			return nil
		}
		targets, sources, err := validateEnvelope(ctx, r, in)
		if err != nil {
			return err
		}
		if err := r.UpdateEnvelope(ctx, id, strings.TrimSpace(in.Name), time.Now().UTC()); err != nil {
			return err
		}
		return replaceEnvelopeParts(ctx, r, id, targets, sources)
	})
	if err != nil || !found {
		return nil, err
	}
	return s.ByID(ctx, id)
}

func (s Envelopes) Delete(ctx context.Context, id int64) error {
	return s.repo().DeleteEnvelope(ctx, id)
}

// Close switches an envelope off: it takes nothing until reopened. A missing
// envelope is (nil, nil).
func (s Envelopes) Close(ctx context.Context, id int64) (*Envelope, error) {
	now := time.Now().UTC()
	return s.setClosed(ctx, id, &now)
}

func (s Envelopes) Reopen(ctx context.Context, id int64) (*Envelope, error) {
	return s.setClosed(ctx, id, nil)
}

func (s Envelopes) setClosed(ctx context.Context, id int64, at *time.Time) (*Envelope, error) {
	cur, err := s.repo().Envelopes(ctx, &id)
	if err != nil || len(cur) == 0 {
		return nil, err
	}
	if err := s.repo().SetEnvelopeClosed(ctx, id, at, time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.ByID(ctx, id)
}

// Reorder sets the priority: ids first fills first.
func (s Envelopes) Reorder(ctx context.Context, ids []int64) error {
	return store.Tx(ctx, s.DB, func(tx store.DB) error {
		for i, id := range ids {
			if err := (repo.Repo{DB: tx}).SetEnvelopeSortOrder(ctx, id, int64(i)); err != nil {
				return err
			}
		}
		return nil
	})
}

func replaceEnvelopeParts(ctx context.Context, r repo.Repo, id int64, targets []money.Money, sources []repo.EnvelopeSource) error {
	if err := r.ReplaceEnvelopeTargets(ctx, id, targets); err != nil {
		return err
	}
	return r.ReplaceEnvelopeSources(ctx, id, sources)
}

// validateEnvelope checks the save rules and turns the input into stored form.
func validateEnvelope(ctx context.Context, r repo.Repo, in EnvelopeInput) ([]money.Money, []repo.EnvelopeSource, error) {
	if strings.TrimSpace(in.Name) == "" {
		return nil, nil, ErrEnvelopeName
	}
	if len(in.Targets) == 0 {
		return nil, nil, ErrEnvelopeNoTargets
	}
	targets := make([]money.Money, 0, len(in.Targets))
	targetCurrency := map[int64]bool{}
	for _, t := range in.Targets {
		unit, err := r.CurrencyUnit(ctx, t.CurrencyID)
		if err != nil {
			return nil, nil, err
		}
		if unit == nil {
			return nil, nil, ErrUnknownCurrency
		}
		if targetCurrency[t.CurrencyID] {
			return nil, nil, ErrEnvelopeDuplicateTarget
		}
		targetCurrency[t.CurrencyID] = true
		amount, ok := exactPositive(t.Amount, *unit)
		if !ok {
			return nil, nil, ErrEnvelopeAmount
		}
		targets = append(targets, amount)
	}

	sources := make([]repo.EnvelopeSource, 0, len(in.Sources))
	seen := map[int64]bool{}
	covered := map[int64]bool{}
	for _, src := range in.Sources {
		acc, err := r.Account(ctx, src.AccountID)
		if err != nil {
			return nil, nil, err
		}
		if acc == nil {
			return nil, nil, ErrUnknownAccount
		}
		if !envelopeSourceTypes[acc.Type] {
			return nil, nil, ErrEnvelopeSourceType
		}
		if seen[src.AccountID] {
			return nil, nil, ErrEnvelopeDuplicateSource
		}
		seen[src.AccountID] = true
		if !targetCurrency[acc.Currency.ID] {
			return nil, nil, ErrEnvelopeSourceNoTarget
		}
		covered[acc.Currency.ID] = true
		es := repo.EnvelopeSource{AccountID: src.AccountID}
		if src.Cap != nil {
			c, ok := exactPositive(*src.Cap, acc.Currency.Unit())
			if !ok {
				return nil, nil, ErrEnvelopeCap
			}
			minor := c.Minor()
			es.Cap = &minor
		}
		sources = append(sources, es)
	}
	for cur := range targetCurrency {
		if !covered[cur] {
			return nil, nil, ErrEnvelopeTargetNoSource
		}
	}
	return targets, sources, nil
}

// exactPositive is d as money when it is positive, within range and has no
// more decimals than the unit: it is refused, never rounded.
func exactPositive(d decimal.Decimal, unit money.Unit) (money.Money, bool) {
	if !d.IsPositive() || !d.Round(int32(unit.Decimals)).Equal(d) {
		return money.Money{}, false
	}
	m, err := money.FromInput(d, unit)
	return m, err == nil
}
