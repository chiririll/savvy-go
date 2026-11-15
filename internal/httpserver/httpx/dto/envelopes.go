package dto

import (
	"time"

	"savvy-go/internal/ledger"
	"savvy-go/internal/money"
)

type SourceTake struct {
	AccountID int64       `json:"accountId"`
	Amount    money.Money `json:"amount"`
}

type EnvelopeTarget struct {
	CurrencyID int64        `json:"currencyId"`
	Amount     money.Money  `json:"amount"`
	Filled     money.Money  `json:"filled"`
	Complete   bool         `json:"complete"`
	Takes      []SourceTake `json:"takes"`
}

type EnvelopeSource struct {
	AccountID int64        `json:"accountId"`
	Cap       *money.Money `json:"cap"`
}

type Envelope struct {
	ID        int64            `json:"id"`
	Name      string           `json:"name"`
	SortOrder int64            `json:"sortOrder"`
	Closed    bool             `json:"closed"`
	ClosedAt  *time.Time       `json:"closedAt"`
	Complete  bool             `json:"complete"`
	Targets   []EnvelopeTarget `json:"targets"`
	Sources   []EnvelopeSource `json:"sources"`
}

func NewEnvelope(e ledger.Envelope) Envelope {
	return Envelope{
		ID: e.ID, Name: e.Name, SortOrder: e.SortOrder, Closed: e.Closed, ClosedAt: utc(e.ClosedAt),
		Complete: e.Complete,
		Targets: Map(e.Targets, func(t ledger.EnvelopeTarget) EnvelopeTarget {
			return EnvelopeTarget{
				CurrencyID: t.Amount.Unit().ID, Amount: t.Amount, Filled: t.Filled, Complete: t.Complete,
				Takes: Map(t.Takes, func(k ledger.SourceTake) SourceTake {
					return SourceTake{AccountID: k.AccountID, Amount: k.Amount}
				}),
			}
		}),
		Sources: Map(e.Sources, func(s ledger.EnvelopeSource) EnvelopeSource {
			return EnvelopeSource{AccountID: s.AccountID, Cap: s.Cap}
		}),
	}
}

// EnvelopeAccount is a source account with its balance split between the
// envelopes (assigned) and what is left (unassigned).
type EnvelopeAccount struct {
	ID         int64       `json:"id"`
	Name       string      `json:"name"`
	CurrencyID int64       `json:"currencyId"`
	IsActive   bool        `json:"isActive"`
	Balance    money.Money `json:"balance"`
	Assigned   money.Money `json:"assigned"`
	Unassigned money.Money `json:"unassigned"`
}

type EnvelopeList struct {
	Envelopes []Envelope        `json:"envelopes"`
	Accounts  []EnvelopeAccount `json:"accounts"`
}

func NewEnvelopeList(l ledger.EnvelopeList) EnvelopeList {
	return EnvelopeList{
		Envelopes: Map(l.Envelopes, NewEnvelope),
		Accounts: Map(l.Accounts, func(a ledger.EnvelopeAccount) EnvelopeAccount {
			return EnvelopeAccount{
				ID: a.Account.ID, Name: a.Account.Name, CurrencyID: a.Account.CurrencyID, IsActive: a.Account.IsActive,
				Balance: a.Account.Balance, Assigned: a.Assigned, Unassigned: a.Unassigned,
			}
		}),
	}
}
