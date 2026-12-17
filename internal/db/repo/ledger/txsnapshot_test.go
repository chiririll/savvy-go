package ledger_test

import (
	"encoding/json"
	"testing"

	ledgerrepo "savvy-go/internal/db/repo/ledger"
)

func TestTransactionSnapshotJSON(t *testing.T) {
	const full = `{"id":13,"type":"expense","status":"confirmed","description":"Lunch","date":"2026-01-01","day_order":12,` +
		`"external_source":"api","external_id":"receipt","created_by":4,"created_at":"2026-01-01T08:00:00Z",` +
		`"updated_at":"2026-01-02T08:00:00Z","payments":[{"account_id":2,"minor":-1879}],` +
		`"lines":[{"currency_id":3,"minor":1879}],"tag_ids":[5]}`
	const minimal = `{"id":13,"type":"expense","status":"pending","payments":[],"lines":[],"tag_ids":[]}`
	for _, raw := range []string{full, minimal} {
		var snapshot ledgerrepo.TxSnapshot
		if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(snapshot)
		if err != nil || string(got) != raw {
			t.Fatalf("round trip = %s, %v; want %s", got, err, raw)
		}
	}
}
