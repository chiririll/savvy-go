package seed

import (
	"context"
	"testing"
	"time"

	"savvy-go/internal/ledger"
	"savvy-go/internal/signing"
	"savvy-go/internal/store/sqlite/sqlitetest"
)

// The demo has envelopes in priority order, filled from its balances.
func TestDemoHasEnvelopes(t *testing.T) {
	ctx := context.Background()
	st := sqlitetest.Open(t)
	key, err := signing.Generate(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)
	manifest, err := Demo(ctx, st, signing.KeyRing{Holder: signing.NewHolder(key)}, Options{Now: now})
	if err != nil || manifest == nil {
		t.Fatalf("Demo = %v, %v", manifest, err)
	}
	var demoID int64
	for _, sp := range manifest.Spaces {
		if sp.Name == "Demo" {
			demoID = sp.ID
		}
	}
	db, err := st.Space(ctx, demoID)
	if err != nil {
		t.Fatal(err)
	}
	list, err := (ledger.Envelopes{DB: db}).List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Emergency fund", "Italy trip", "New laptop", "Winter tires"}
	if len(list.Envelopes) != len(want) {
		t.Fatalf("envelopes = %+v", list.Envelopes)
	}
	for i, e := range list.Envelopes {
		if e.Name != want[i] {
			t.Errorf("envelope %d = %q, want %q", i, e.Name, want[i])
		}
	}
	laptop, tires := list.Envelopes[2], list.Envelopes[3]
	if laptop.Complete || laptop.Closed {
		t.Errorf("laptop complete=%v closed=%v, want open and short (capped below its target)", laptop.Complete, laptop.Closed)
	}
	if !tires.Closed || tires.Complete || !tires.Targets[0].Filled.IsZero() {
		t.Errorf("tires = %+v, want closed and unfilled", tires)
	}
	if len(list.Accounts) == 0 {
		t.Error("no source accounts listed")
	}
	for _, e := range list.Envelopes {
		for _, tg := range e.Targets {
			t.Logf("%s: %s of %s", e.Name, tg.Filled, tg.Amount)
		}
	}
}
