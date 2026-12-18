package dto_test

import (
	"github.com/shopspring/decimal"

	"savvy-go/internal/importer"
	"testing"

	"savvy-go/internal/httpserver/httpx/dto"
	"savvy-go/internal/money"
	"savvy-go/internal/reports"
)

func TestReportShapes(t *testing.T) {
	unit := money.Unit{ID: 1, Decimals: 2}
	usd := money.Zero(unit)
	ten := money.New(1000, unit)

	// Nothing to compare with: optionals are null, lists are [], the currency is
	// null while there is no base.
	got := decode(t, dto.NewOverview(reports.OverviewReport{
		Income: reports.Metric[money.Money]{Value: ten},
	}))
	income := got["income"].(map[string]any)
	if income["value"] != 10.0 || income["previous"] != nil {
		t.Errorf("income = %v", income)
	}
	if s, ok := income["sparkline"].([]any); !ok || len(s) != 0 {
		t.Errorf("sparkline = %v, want []", income["sparkline"])
	}
	if got["currency"] != nil {
		t.Errorf("currency = %v, want null", got["currency"])
	}

	// The comparison fields of a cash-flow point are left out, not null.
	cash := decode(t, dto.NewCashFlow(reports.CashFlowReport{Items: []reports.CashFlowPoint{
		{Date: "2024-01-01", Income: usd, Expenses: usd, Balance: usd},
		{
			Date:         "2024-01-02",
			Income:       usd,
			Expenses:     usd,
			Balance:      usd,
			PrevIncome:   &ten,
			PrevExpenses: &ten,
			PrevBalance:  &ten,
		},
	}}))
	items := cash["items"].([]any)
	if _, has := items[0].(map[string]any)["prevIncome"]; has {
		t.Errorf("prevIncome present without a comparison: %v", items[0])
	}
	if items[1].(map[string]any)["prevBalance"] != 10.0 {
		t.Errorf("prevBalance = %v", items[1])
	}

	// An uncategorised top transaction has a null category and description.
	top := decode(t, dto.NewTxTop(reports.TxTopReport{Items: []reports.TopTransaction{
		{ID: 1, Amount: ten, Date: "2024-01-01", Account: reports.TopAccount{ID: 2, Name: "Cash"}, CategoryCount: 3, AccountCount: 2},
	}}))
	tx := top["items"].([]any)[0].(map[string]any)
	if tx["category"] != nil || tx["description"] != nil || tx["account"].(map[string]any)["name"] != "Cash" {
		t.Errorf("top = %v", tx)
	}
	if tx["category_count"] != 3.0 || tx["account_count"] != 2.0 {
		t.Errorf("counts = %v, %v", tx["category_count"], tx["account_count"])
	}
}

func TestReportDefaultColorsAreNull(t *testing.T) {
	check := func(row any) {
		t.Helper()
		if color, ok := row.(map[string]any)["color"]; !ok || color != nil {
			t.Errorf("expected explicit null color in %v", row)
		}
	}
	expenses := decode(t, dto.NewExpensesByCategory(reports.ExpensesByCategoryReport{
		Categories: []reports.CategoryExpense{{Children: []reports.CategoryExpense{{}}}},
	}))
	parent := expenses["categories"].([]any)[0].(map[string]any)
	check(parent)
	check(parent["children"].([]any)[0])

	structure := decode(t, dto.NewTxByCategory(reports.TxByCategoryReport{
		Items: []reports.CategoryShare{{}}, Parents: []reports.CategoryRef{{}},
	}))
	check(structure["items"].([]any)[0])
	check(structure["parents"].([]any)[0])

	saved := "#123456"
	dynamics := decode(t, dto.NewTxDynamics(reports.TxDynamicsReport{Datasets: []reports.DynamicsSeries{
		{Name: "Total"}, {ID: 1, Name: "Food", Color: &saved},
	}}))
	datasets := dynamics["datasets"].([]any)
	check(datasets[0])
	if color := datasets[1].(map[string]any)["color"]; color != saved {
		t.Errorf("saved color = %v, want %s", color, saved)
	}

	top := decode(t, dto.NewTxTop(reports.TxTopReport{Items: []reports.TopTransaction{{Category: &reports.TopCategory{}}}}))
	check(top["items"].([]any)[0].(map[string]any)["category"])
}

func TestMoneyFlowShape(t *testing.T) {
	transferred := money.New(1250, money.Unit{ID: 1, Decimals: 2})
	flow := decode(t, dto.NewMoneyFlow(reports.MoneyFlowReport{
		Nodes: []reports.FlowNode{
			{Name: "Cash", Kind: reports.FlowAccount, Entity: reports.FlowAccountRef{ID: 42, CurrencyCode: "EUR"}},
			{Name: "Food", Kind: reports.FlowExpense, Entity: reports.FlowCategoryRef{ID: 7}},
			{Name: "__uncategorised__", Kind: reports.FlowExpense, Entity: reports.FlowCategoryRef{}},
			{Name: "__kept__", Kind: reports.FlowKept},
		},
		Totals: reports.FlowTotals{Transferred: transferred}, Currency: "USD",
	}))
	nodes := flow["nodes"].([]any)
	account := nodes[0].(map[string]any)
	ref, _ := account["entity"].(map[string]any)
	if len(account) != 3 || account["name"] != "Cash" || account["kind"] != "account" || len(ref) != 2 || ref["id"] != 42.0 || ref["currencyCode"] != "EUR" {
		t.Errorf("account node = %v", account)
	}
	for i, want := range []any{7.0, nil} {
		node := nodes[i+1].(map[string]any)
		ref, _ := node["entity"].(map[string]any)
		if id, ok := ref["id"]; !ok || id != want || len(ref) != 1 || len(node) != 3 || node["kind"] != "expense" {
			t.Errorf("category node = %v, want category ID %v", node, want)
		}
	}
	kept := nodes[3].(map[string]any)
	if len(kept) != 2 || kept["name"] != "__kept__" || kept["kind"] != "kept" {
		t.Errorf("kept node = %v, want only name and kind", kept)
	}
	if flow["totals"].(map[string]any)["transferred"] != 12.5 || flow["currency"] != "USD" {
		t.Errorf("flow = %v", flow)
	}
	if links, ok := flow["links"].([]any); !ok || len(links) != 0 {
		t.Errorf("links = %v, want []", flow["links"])
	}
}

func TestMoneyFlowHasActivity(t *testing.T) {
	for _, hasActivity := range []bool{false, true} {
		// The graph can be empty even when transfers took place, if they net to zero.
		flow := decode(t, dto.NewMoneyFlow(reports.MoneyFlowReport{HasActivity: hasActivity}))
		if got := flow["hasActivity"]; got != hasActivity {
			t.Errorf("hasActivity = %v, want %t", got, hasActivity)
		}
	}
}

func TestImportPreviewShape(t *testing.T) {
	id := int64(3)
	total := 40
	got := decode(t, dto.NewImportPreview(importer.PreviewResult{
		Transactions: []importer.PreviewRow{
			{Row: 1, Date: "2024-01-02", Type: "expense", Amount: decimal.RequireFromString("12.50"), Status: "new"},
		},
		Summary: importer.PreviewSummary{
			WillCreate: 1, TotalRows: &total, Sampled: 1,
			Categories: []importer.PreviewCategory{{Name: "Food", Type: "expense", Count: 1, MatchID: &id}},
		},
	}))
	row := got["previewTransactions"].([]any)[0].(map[string]any)
	if row["amount"] != 12.5 || row["error"] != nil || row["category"] != nil || row["duplicateOf"] != nil {
		t.Errorf("row = %v", row)
	}
	for _, key := range []string{"tags", "warnings"} {
		if l, ok := row[key].([]any); !ok || len(l) != 0 {
			t.Errorf("%s = %v, want []", key, row[key])
		}
	}
	sum := got["summary"].(map[string]any)
	if sum["totalRows"] != 40.0 || sum["categoriesToCreate"] == nil || sum["currenciesToCreate"] == nil {
		t.Errorf("summary = %v", sum)
	}
	if sum["categories"].([]any)[0].(map[string]any)["matchId"] != 3.0 {
		t.Errorf("categories = %v", sum["categories"])
	}
}
