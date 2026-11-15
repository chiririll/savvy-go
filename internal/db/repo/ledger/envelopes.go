package ledger

import (
	"context"
	"time"

	"savvy-go/internal/db"
	"savvy-go/internal/db/sqlc"
	"savvy-go/internal/money"
)

// Envelope is a stored envelope with its targets and sources. Targets are
// ordered by currency id, sources by position.
type Envelope struct {
	ID        int64
	Name      string
	SortOrder int64
	ClosedAt  *time.Time
	Targets   []money.Money
	Sources   []EnvelopeSource
}

// EnvelopeSource is an account an envelope may take from. Cap is in minor
// units of the account's currency; nil means no limit.
type EnvelopeSource struct {
	AccountID int64
	Cap       *int64
}

// Envelopes lists envelopes in priority order, or the one with id when id is
// not nil.
func (r Repo) Envelopes(ctx context.Context, id *int64) ([]Envelope, error) {
	rows, err := r.q().ListEnvelopes(ctx, db.NullInt64(id))
	if err != nil {
		return nil, err
	}
	targets, err := r.q().ListEnvelopeTargets(ctx)
	if err != nil {
		return nil, err
	}
	sources, err := r.q().ListEnvelopeSources(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Envelope, len(rows))
	at := make(map[int64]int, len(rows))
	for i, x := range rows {
		out[i] = Envelope{ID: x.ID, Name: x.Name, SortOrder: x.SortOrder}
		if t, ok := db.ParseTime(x.ClosedAt); ok {
			out[i].ClosedAt = &t
		}
		at[x.ID] = i
	}
	for _, t := range targets {
		if i, ok := at[t.EnvelopeID]; ok {
			out[i].Targets = append(out[i].Targets,
				money.New(t.Amount, money.Unit{ID: t.CurrencyID, Decimals: int(t.Decimals)}))
		}
	}
	for _, s := range sources {
		if i, ok := at[s.EnvelopeID]; ok {
			out[i].Sources = append(out[i].Sources, EnvelopeSource{AccountID: s.AccountID, Cap: optInt64(s.Cap)})
		}
	}
	return out, nil
}

// NextEnvelopeOrder is the next priority, after the last envelope.
func (r Repo) NextEnvelopeOrder(ctx context.Context) (int64, error) {
	return r.q().NextEnvelopeOrder(ctx)
}

func (r Repo) InsertEnvelope(ctx context.Context, name string, order int64, now time.Time) (int64, error) {
	res, err := r.q().InsertEnvelope(ctx, sqlc.InsertEnvelopeParams{
		Name: name, SortOrder: order, CreatedAt: db.TimeNS(now), UpdatedAt: db.TimeNS(now),
	})
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r Repo) UpdateEnvelope(ctx context.Context, id int64, name string, now time.Time) error {
	return r.q().UpdateEnvelope(ctx, sqlc.UpdateEnvelopeParams{Name: name, UpdatedAt: db.TimeNS(now), ID: id})
}

// SetEnvelopeClosed closes the envelope at closedAt, or reopens it when nil.
func (r Repo) SetEnvelopeClosed(ctx context.Context, id int64, closedAt *time.Time, now time.Time) error {
	return r.q().SetEnvelopeClosed(ctx, sqlc.SetEnvelopeClosedParams{
		ClosedAt: db.NullTime(closedAt), UpdatedAt: db.TimeNS(now), ID: id,
	})
}

func (r Repo) SetEnvelopeSortOrder(ctx context.Context, id int64, order int64) error {
	return r.q().SetEnvelopeOrder(ctx, sqlc.SetEnvelopeOrderParams{SortOrder: order, ID: id})
}

func (r Repo) DeleteEnvelope(ctx context.Context, id int64) error {
	return r.q().DeleteEnvelope(ctx, id)
}

// ReplaceEnvelopeTargets stores targets as the whole set of the envelope.
func (r Repo) ReplaceEnvelopeTargets(ctx context.Context, id int64, targets []money.Money) error {
	if err := r.q().DeleteEnvelopeTargets(ctx, id); err != nil {
		return err
	}
	for _, t := range targets {
		if err := r.q().InsertEnvelopeTarget(ctx, sqlc.InsertEnvelopeTargetParams{
			EnvelopeID: id, CurrencyID: t.Unit().ID, Amount: t.Minor(),
		}); err != nil {
			return err
		}
	}
	return nil
}

// ReplaceEnvelopeSources stores sources as the whole ordered set of the envelope.
func (r Repo) ReplaceEnvelopeSources(ctx context.Context, id int64, sources []EnvelopeSource) error {
	if err := r.q().DeleteEnvelopeSources(ctx, id); err != nil {
		return err
	}
	for i, s := range sources {
		if err := r.q().InsertEnvelopeSource(ctx, sqlc.InsertEnvelopeSourceParams{
			EnvelopeID: id, AccountID: s.AccountID, Position: int64(i), Cap: db.NullInt64(s.Cap),
		}); err != nil {
			return err
		}
	}
	return nil
}
