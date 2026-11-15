package seed

import (
	"github.com/shopspring/decimal"

	"savvy-go/internal/ledger"
)

// createEnvelopes marks part of the demo money for goals, in priority order:
//   - an emergency fund from savings;
//   - a trip that takes from the accounts in dollars and from the euro account
//     in euros, in two currencies;
//   - a laptop whose sources are capped (700 in all) below its 1 800 target, so
//     it is always short, and shows which higher envelopes took what;
//   - closed winter tires, which take nothing.
func (s *seeder) createEnvelopes(accounts map[string]*ledger.Account, usd, eur *ledger.Currency) error {
	savings, checking, cash, euroAcc := accounts["savings"], accounts["checking"], accounts["cash"], accounts["eur"]
	if savings == nil || checking == nil || cash == nil {
		return nil
	}
	if _, err := s.envelopes.Create(s.ctx, ledger.EnvelopeInput{
		Name:    "Emergency fund",
		Targets: []ledger.EnvelopeTargetInput{{CurrencyID: usd.ID, Amount: decimal.NewFromInt(15000)}},
		Sources: []ledger.EnvelopeSourceInput{{AccountID: savings.ID}},
	}); err != nil {
		return err
	}
	trip := ledger.EnvelopeInput{
		Name:    "Italy trip",
		Targets: []ledger.EnvelopeTargetInput{{CurrencyID: usd.ID, Amount: decimal.NewFromInt(12000)}},
		Sources: []ledger.EnvelopeSourceInput{{AccountID: savings.ID}, {AccountID: checking.ID}},
	}
	if euroAcc != nil && eur != nil {
		trip.Targets = append(trip.Targets, ledger.EnvelopeTargetInput{CurrencyID: eur.ID, Amount: decimal.NewFromInt(2500)})
		trip.Sources = append(trip.Sources, ledger.EnvelopeSourceInput{AccountID: euroAcc.ID})
	}
	if _, err := s.envelopes.Create(s.ctx, trip); err != nil {
		return err
	}
	capChecking, capCash := decimal.NewFromInt(500), decimal.NewFromInt(200)
	if _, err := s.envelopes.Create(s.ctx, ledger.EnvelopeInput{
		Name:    "New laptop",
		Targets: []ledger.EnvelopeTargetInput{{CurrencyID: usd.ID, Amount: decimal.NewFromInt(1800)}},
		Sources: []ledger.EnvelopeSourceInput{
			{AccountID: checking.ID, Cap: &capChecking},
			{AccountID: cash.ID, Cap: &capCash},
		},
	}); err != nil {
		return err
	}
	tires, err := s.envelopes.Create(s.ctx, ledger.EnvelopeInput{
		Name:    "Winter tires",
		Targets: []ledger.EnvelopeTargetInput{{CurrencyID: usd.ID, Amount: decimal.NewFromInt(600)}},
		Sources: []ledger.EnvelopeSourceInput{{AccountID: checking.ID}},
	})
	if err != nil {
		return err
	}
	_, err = s.envelopes.Close(s.ctx, tires.ID)
	return err
}
