// Package envelopes serves /envelopes of a space: money in the accounts marked
// for a purpose. The fill is computed from the balances on every read.
package envelopes

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/shopspring/decimal"

	"savvy-go/internal/httpserver/httpx"
	"savvy-go/internal/httpserver/httpx/dto"
	"savvy-go/internal/ledger"
)

func index(w http.ResponseWriter, r *http.Request) {
	list, err := httpx.Scope(r).Envelopes.List(r.Context())
	if err != nil {
		httpx.WriteMessage(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteData(w, http.StatusOK, dto.NewEnvelopeList(list))
}

func store(w http.ResponseWriter, r *http.Request) {
	in, _, ok := decodeEnvelope(w, r, nil)
	if !ok {
		return
	}
	e, err := httpx.Scope(r).Envelopes.Create(r.Context(), in)
	if err != nil {
		httpx.WriteMessage(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	httpx.WriteData(w, http.StatusCreated, dto.NewEnvelope(*e))
}

func show(w http.ResponseWriter, r *http.Request) {
	e := param(w, r)
	if e == nil {
		return
	}
	httpx.WriteData(w, http.StatusOK, dto.NewEnvelope(*e))
}

func update(w http.ResponseWriter, r *http.Request) {
	cur := param(w, r)
	if cur == nil {
		return
	}
	in, closed, ok := decodeEnvelope(w, r, cur)
	if !ok {
		return
	}
	svc := httpx.Scope(r).Envelopes
	e, err := svc.Update(r.Context(), cur.ID, in)
	if err == nil && e != nil && closed != nil && *closed != e.Closed {
		if *closed {
			e, err = svc.Close(r.Context(), cur.ID)
		} else {
			e, err = svc.Reopen(r.Context(), cur.ID)
		}
	}
	if err != nil || e == nil {
		msg := "Not found."
		if err != nil {
			msg = err.Error()
		}
		httpx.WriteMessage(w, http.StatusUnprocessableEntity, msg)
		return
	}
	httpx.WriteData(w, http.StatusOK, dto.NewEnvelope(*e))
}

func destroy(w http.ResponseWriter, r *http.Request) {
	e := param(w, r)
	if e == nil {
		return
	}
	if err := httpx.Scope(r).Envelopes.Delete(r.Context(), e.ID); err != nil {
		httpx.WriteMessage(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func reorder(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpx.WriteValidation(w, map[string][]string{"ids": {"The ids field is required."}})
		return
	}
	if err := httpx.Scope(r).Envelopes.Reorder(r.Context(), body.IDs); err != nil {
		httpx.WriteMessage(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	httpx.WriteSuccess(w)
}

func param(w http.ResponseWriter, r *http.Request) *ledger.Envelope {
	return httpx.Lookup(w, r, httpx.Scope(r).Envelopes.ByID)
}

// decodeEnvelope reads an envelope from the body; on update, over base: fields
// the body leaves out keep their values, so a body of {"closed": true} only
// closes. closed is nil when the body does not send it.
func decodeEnvelope(w http.ResponseWriter, r *http.Request, base *ledger.Envelope) (ledger.EnvelopeInput, *bool, bool) {
	type target struct {
		CurrencyID int64           `json:"currency_id"`
		Amount     decimal.Decimal `json:"amount"`
	}
	type source struct {
		AccountID int64            `json:"account_id"`
		Cap       *decimal.Decimal `json:"cap"`
	}
	var body struct {
		Name    string   `json:"name"`
		Targets []target `json:"targets"`
		Sources []source `json:"sources"`
		Closed  *bool    `json:"closed"`
	}
	if base != nil {
		body.Name = base.Name
		for _, t := range base.Targets {
			body.Targets = append(body.Targets, target{CurrencyID: t.Amount.Unit().ID, Amount: t.Amount.Decimal()})
		}
		for _, s := range base.Sources {
			src := source{AccountID: s.AccountID}
			if s.Cap != nil {
				c := s.Cap.Decimal()
				src.Cap = &c
			}
			body.Sources = append(body.Sources, src)
		}
	}
	// Slices the body sends replace the base's; unmarshalling into a non-nil
	// slice would reuse its elements, so they are cleared when sent.
	if base != nil {
		var sent map[string]json.RawMessage
		raw, err := io.ReadAll(r.Body)
		if err == nil {
			err = json.Unmarshal(raw, &sent)
		}
		if err != nil {
			httpx.WriteValidation(w, map[string][]string{"name": {"The given data was invalid."}})
			return ledger.EnvelopeInput{}, nil, false
		}
		if _, ok := sent["targets"]; ok {
			body.Targets = nil
		}
		if _, ok := sent["sources"]; ok {
			body.Sources = nil
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			httpx.WriteValidation(w, map[string][]string{"name": {"The given data was invalid."}})
			return ledger.EnvelopeInput{}, nil, false
		}
	} else if _, ok := httpx.DecodeSent(w, r, &body, "name"); !ok {
		return ledger.EnvelopeInput{}, nil, false
	}
	in := ledger.EnvelopeInput{Name: body.Name}
	for _, t := range body.Targets {
		in.Targets = append(in.Targets, ledger.EnvelopeTargetInput{CurrencyID: t.CurrencyID, Amount: t.Amount})
	}
	for _, s := range body.Sources {
		in.Sources = append(in.Sources, ledger.EnvelopeSourceInput{AccountID: s.AccountID, Cap: s.Cap})
	}
	return in, body.Closed, true
}
