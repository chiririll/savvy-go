package ledger

import "savvy-go/internal/money"

// The envelope fill is computed, never stored: envelopes and the current
// account balances go in, and what each envelope target got comes out. It is
// pure (no database, no clock) and never converts currencies, so a target is
// filled only from accounts in its own currency.

// FillAccount is an account that may feed envelopes.
type FillAccount struct {
	ID      int64
	Balance money.Money
	// Active is false for a deactivated account: it gives nothing.
	Active bool
}

// FillSource is an account an envelope may take from.
type FillSource struct {
	AccountID int64
	// Cap limits what is taken from the account, in its currency. Nil: no limit.
	Cap *money.Money
}

// FillEnvelope is an envelope as the fill sees it. Sources are in the order
// they are tried; at most one target per currency.
type FillEnvelope struct {
	ID      int64
	Closed  bool
	Targets []money.Money
	Sources []FillSource
}

// SourceTake is the amount one account gave to one target.
type SourceTake struct {
	AccountID int64
	Amount    money.Money
}

// TargetFill is what a target got.
type TargetFill struct {
	Target   money.Money
	Filled   money.Money
	Complete bool
	Takes    []SourceTake
}

// EnvelopeFill is the result for one envelope. Complete means every target is.
type EnvelopeFill struct {
	EnvelopeID int64
	Targets    []TargetFill
	Complete   bool
}

// AccountFill splits an account's balance: Assigned went to envelopes,
// Unassigned is the rest. A negative balance counts as zero.
type AccountFill struct {
	Assigned   money.Money
	Unassigned money.Money
}

// FillResult has the envelopes in the order given (priority) and the split of
// every account given, by account id.
type FillResult struct {
	Envelopes []EnvelopeFill
	Accounts  map[int64]AccountFill
}

// ComputeFill fills envelopes in the order given: each target takes from the
// envelope's sources in their order, as much as the account still has, the
// source's cap and the target's need allow. It is greedy on purpose, so a
// shortfall can always be explained by the higher envelope that took the money.
func ComputeFill(accounts []FillAccount, envelopes []FillEnvelope) FillResult {
	byID := make(map[int64]FillAccount, len(accounts))
	free := make(map[int64]money.Money, len(accounts))
	for _, a := range accounts {
		byID[a.ID] = a
		if a.Active && a.Balance.IsPositive() {
			free[a.ID] = a.Balance
		} else {
			free[a.ID] = money.Zero(a.Balance.Unit())
		}
	}

	res := FillResult{Accounts: make(map[int64]AccountFill, len(accounts))}
	for _, env := range envelopes {
		ef := EnvelopeFill{EnvelopeID: env.ID, Complete: len(env.Targets) > 0}
		for _, target := range env.Targets {
			tf := TargetFill{Target: target, Filled: money.Zero(target.Unit())}
			if !env.Closed {
				for _, src := range env.Sources {
					acc, ok := byID[src.AccountID]
					if !ok || acc.Balance.Unit() != target.Unit() {
						continue
					}
					take := tf.Target.Sub(tf.Filled)
					if take.Cmp(free[src.AccountID]) > 0 {
						take = free[src.AccountID]
					}
					if src.Cap != nil && take.Cmp(*src.Cap) > 0 {
						take = *src.Cap
					}
					if !take.IsPositive() {
						continue
					}
					free[src.AccountID] = free[src.AccountID].Sub(take)
					tf.Filled = tf.Filled.Add(take)
					tf.Takes = append(tf.Takes, SourceTake{AccountID: src.AccountID, Amount: take})
				}
			}
			tf.Complete = tf.Filled.Equal(tf.Target)
			ef.Complete = ef.Complete && tf.Complete
			ef.Targets = append(ef.Targets, tf)
		}
		res.Envelopes = append(res.Envelopes, ef)
	}

	for _, a := range accounts {
		avail := money.Max(a.Balance, money.Zero(a.Balance.Unit()))
		// An inactive account gave nothing, so all of it is unassigned.
		unassigned := free[a.ID]
		if !a.Active {
			unassigned = avail
		}
		res.Accounts[a.ID] = AccountFill{Assigned: avail.Sub(unassigned), Unassigned: unassigned}
	}
	return res
}
