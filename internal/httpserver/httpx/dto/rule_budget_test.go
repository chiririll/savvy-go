package dto_test

import (
	"testing"
	"time"

	"savvy-go/internal/automation"
	"savvy-go/internal/httpserver/httpx/dto"
	"savvy-go/internal/ledger"
	"savvy-go/internal/money"
)

func TestAutomationRuleWireShape(t *testing.T) {
	last := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("east", 3600))
	got := marshal(t, dto.NewAutomationRule(automation.Rule{
		ID: 1, Name: "label", TriggerType: "on_transaction_create", Priority: 50,
		Conditions: map[string]any{"match": "all"}, Actions: []map[string]any{}, IsActive: true,
		RunStats: automation.RunStats{RunsCount: 2, LastRunAt: &last},
	}))
	want := `{"id":1,"name":"label","description":null,"triggerType":"on_transaction_create","priority":50,` +
		`"conditions":{"match":"all"},"actions":[],"isActive":true,"stopProcessing":false,` +
		`"runsCount":2,"lastRunAt":"2026-01-02T02:04:05Z","createdAt":null,"updatedAt":null}`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

func TestBudgetWireShape(t *testing.T) {
	start := "2026-01-01"
	got := marshal(t, dto.NewBudget(ledger.Budget{
		ID: 2, Name: "Food", Amount: money.New(1250, usd), Period: "monthly", StartDate: &start, IsActive: true,
	}))
	want := `{"id":2,"name":"Food","amount":12.5,"currency":null,"period":"monthly","startDate":"2026-01-01",` +
		`"endDate":null,"isGlobal":false,"notifyAtPercent":null,"isActive":true,"categories":[],"tags":[],"progress":null}`
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
