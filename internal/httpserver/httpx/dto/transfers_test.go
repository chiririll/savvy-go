package dto_test

import (
	"testing"

	"savvy-go/internal/httpserver/httpx/dto"
	"savvy-go/internal/transfers"
)

func TestTransferReviewJSONIsFlat(t *testing.T) {
	v := transfers.View{
		Transfer: transfers.Transfer{
			UUID: "x", Date: "2026-03-01", Version: 3,
			From: transfers.Side{AccountID: 1, Amount: 1250, Currency: "USD", Decimals: 2},
			To:   transfers.Side{AccountID: 2, Amount: 2000, Currency: "EUR", Decimals: 2},
		},
		Outgoing: true, Frozen: true, Verified: true, NeedsAttention: true,
	}
	review := "changed_remote"
	v.Status, v.Review = "in_review", &review
	v.Remote = &transfers.Transfer{From: v.From, To: v.To, Date: v.Date, DeletedAt: &v.Date}
	const want = `{"uuid":"x","from":{"amount":"12.5","currency":"USD","accountId":1},` +
		`"to":{"amount":"20","currency":"EUR"},"outgoing":true,"date":"2026-03-01","description":null,"version":3,` +
		`"status":"in_review","review":"changed_remote","needsAttention":true,"frozen":true,"verified":true,` +
		`"deleted":false,"remote":{"from":{"amount":"12.5","currency":"USD"},` +
		`"to":{"amount":"20","currency":"EUR"},"date":"2026-03-01","description":null,"deleted":true}}`
	if got := marshal(t, dto.NewTransfer(v, false)); got != want {
		t.Fatalf("transfer JSON = %s, want %s", got, want)
	}
}
