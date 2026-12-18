//go:build integration

package integration

import (
	"net/http"
	"slices"
	"testing"
)

// A transaction goes in and comes out as payments and lines; the soft check
// reports a difference without refusing the save.
func TestTransactionPaymentsAndLinesOnTheWire(t *testing.T) {
	a := newTestApp(t)
	sess := a.issue(a.createUser("wire-tx@test.com", "secret1", roleEditor), false)
	acc, cat := seedMoney(t, a, sess)

	res := a.do("POST", "/api/transactions", flowIn("expense", acc, cat, "12.34", "2024-01-15"), sess.Token, sess.CSRF)
	body := decodeJSON(t, res)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create %d %v", res.StatusCode, body)
	}
	tx := body["data"].(map[string]any)
	if got := len(tx["payments"].([]any)); got != 1 {
		t.Fatalf("payments = %v", tx["payments"])
	}
	pay := tx["payments"].([]any)[0].(map[string]any)
	line := tx["lines"].([]any)[0].(map[string]any)
	if pay["amount"] != -12.34 || pay["accountId"] != float64(acc) || line["amount"] != 12.34 ||
		line["categoryId"] != float64(cat) || tx["amount"] != 12.34 || tx["difference"] != nil {
		t.Fatalf("payment %v line %v amount %v difference %v", pay, line, tx["amount"], tx["difference"])
	}
	if actions := tx["actions"].(map[string]any); actions["edit"] != true || actions["editDetails"] != true {
		t.Errorf("actions = %v", actions)
	}
	id := itoa(int64(tx["id"].(float64)))

	// Paying more than the lines say is reported, not refused.
	off := flowIn("expense", acc, cat, "10", "2024-01-15")
	off["payments"] = []map[string]any{{"account_id": acc, "amount": "-15"}}
	res = a.do("POST", "/api/transactions", off, sess.Token, sess.CSRF)
	body = decodeJSON(t, res)
	if res.StatusCode != http.StatusCreated || body["data"].(map[string]any)["difference"] != float64(5) {
		t.Errorf("a difference: %d %v", res.StatusCode, body)
	}

	// The flat shape of older versions is told apart from a mistake in the new one.
	old := map[string]any{"type": "expense", "account_id": acc, "amount": 5, "date": "2024-01-15"}
	status(t, a.do("POST", "/api/transactions", old, sess.Token, sess.CSRF), http.StatusUnprocessableEntity, "flat shape")

	// A PATCH keeps what it leaves out; an explicit null clears the description.
	status(t, a.do("PATCH", "/api/transactions/"+id, map[string]any{"description": "Lunch"}, sess.Token, sess.CSRF), 200, "describe")
	res = a.do("PATCH", "/api/transactions/"+id, map[string]any{"date": "2024-01-16"}, sess.Token, sess.CSRF)
	tx = decodeJSON(t, res)["data"].(map[string]any)
	if tx["description"] != "Lunch" || tx["date"] != "2024-01-16" || len(tx["payments"].([]any)) != 1 ||
		len(tx["lines"].([]any)) != 1 {
		t.Errorf("patch dropped something: %v", tx)
	}
	res = a.do("PATCH", "/api/transactions/"+id, map[string]any{"description": nil}, sess.Token, sess.CSRF)
	if got := decodeJSON(t, res)["data"].(map[string]any)["description"]; got != nil {
		t.Errorf("description = %v after null, want null", got)
	}
}

// A recurring rule keeps one pending occurrence: confirming or skipping it
// makes the next, and the open one can be neither edited nor deleted.
func TestRecurringRuleOccurrencesOnTheWire(t *testing.T) {
	a := newTestApp(t)
	sess := a.issue(a.createUser("wire-rec@test.com", "secret1", roleEditor), false)
	acc, cat := seedMoney(t, a, sess)

	template := flowIn("expense", acc, cat, "50", "")
	delete(template, "date")
	res := a.do("POST", "/api/recurring", map[string]any{
		"template": template,
		"schedule": map[string]any{"frequency": "monthly", "interval": 1, "day_of_month": 5, "start": "2030-01-05"},
	}, sess.Token, sess.CSRF)
	rule := decodeJSON(t, res)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create rule %d %v", res.StatusCode, rule)
	}
	if got := rule["data"].(map[string]any)["nextRunDate"]; got != "2030-01-05" {
		t.Errorf("nextRunDate = %v", got)
	}
	// The rule arrives with the amount its transaction will show.
	if got := rule["data"].(map[string]any)["rowAmount"].(map[string]any)["main"].(map[string]any)["amount"]; got != float64(50) {
		t.Errorf("rule rowAmount = %v, want 50", got)
	}

	pending := func() []map[string]any {
		var out []map[string]any
		data := decodeJSON(t, a.do("GET", "/api/transactions?status=pending", nil, sess.Token, ""))["data"].([]any)
		for _, row := range data {
			out = append(out, row.(map[string]any))
		}
		return out
	}
	open := pending()
	if len(open) != 1 || open[0]["date"] != "2030-01-05" {
		t.Fatalf("the rule's first occurrence: %v", open)
	}
	id := itoa(int64(open[0]["id"].(float64)))
	actions := open[0]["actions"].(map[string]any)
	if actions["confirm"] != true || actions["skip"] != true || actions["edit"] != false || actions["delete"] != false {
		t.Errorf("an open occurrence is confirmed or skipped: %v", actions)
	}
	if rs := open[0]["restrictions"].([]any); len(rs) != 1 || rs[0].(map[string]any)["reason"] != "recurring_pending" {
		t.Errorf("restrictions = %v", open[0]["restrictions"])
	}
	status(t, a.do("PATCH", "/api/transactions/"+id, map[string]any{"description": "x"}, sess.Token, sess.CSRF), 422, "edit")
	status(t, a.do("DELETE", "/api/transactions/"+id, nil, sess.Token, sess.CSRF), 422, "delete")

	status(t, a.do("POST", "/api/transactions/"+id+"/confirm", map[string]any{"date": "2024-01-15"}, sess.Token, sess.CSRF),
		200, "confirm")
	open = pending()
	if len(open) != 1 || open[0]["date"] != "2030-02-05" {
		t.Fatalf("confirming makes the next occurrence: %v", open)
	}
	id = itoa(int64(open[0]["id"].(float64)))
	status(t, a.do("POST", "/api/transactions/"+id+"/skip", nil, sess.Token, sess.CSRF), 200, "skip")
	open = pending()
	if len(open) != 1 || open[0]["date"] != "2030-03-05" {
		t.Fatalf("skipping makes the next occurrence: %v", open)
	}

	// A PATCH of the rule keeps what it leaves out.
	ruleID := itoa(int64(rule["data"].(map[string]any)["id"].(float64)))
	res = a.do("PATCH", "/api/recurring/"+ruleID, map[string]any{"is_active": false}, sess.Token, sess.CSRF)
	got := decodeJSON(t, res)["data"].(map[string]any)
	if res.StatusCode != 200 || got["isActive"] != false || got["template"] == nil ||
		got["schedule"].(map[string]any)["start"] != "2030-01-05" {
		t.Errorf("patched rule: %d %v", res.StatusCode, got)
	}
}

// A row arrives ready to draw, and a day's total does not depend on the page.
func TestTransactionRowAmountAndDayTotals(t *testing.T) {
	a := newTestApp(t)
	sess := a.issue(a.createUser("row-amount@test.com", "secret1", roleEditor), false)
	acc, cat := seedMoney(t, a, sess)
	for _, amount := range []string{"10", "5"} {
		status(t, a.do("POST", "/api/transactions", flowIn("expense", acc, cat, amount, "2024-01-15"), sess.Token, sess.CSRF), 201, "create")
	}

	res := a.do("GET", "/api/transactions?per_page=1", nil, sess.Token, sess.CSRF)
	row := decodeJSON(t, res)["data"].([]any)[0].(map[string]any)
	amount := row["rowAmount"].(map[string]any)
	if amount["converted"] != false || amount["main"].(map[string]any)["amount"] == nil || row["receivedAmount"] != nil {
		t.Fatalf("rowAmount = %v received = %v", amount, row["receivedAmount"])
	}

	res = a.do("GET", "/api/transactions-day-totals?dates=2024-01-15", nil, sess.Token, sess.CSRF)
	days := decodeJSON(t, res)["data"].([]any)
	if len(days) != 1 {
		t.Fatalf("days = %v", days)
	}
	total := days[0].(map[string]any)["totals"].([]any)[0].(map[string]any)["amount"]
	if total != float64(-15) {
		t.Errorf("the day netted %v, want -15 although the page holds one row", total)
	}
	status(t, a.do("GET", "/api/transactions-day-totals", nil, sess.Token, sess.CSRF), http.StatusUnprocessableEntity, "no days")
}

func TestTransactionDrillThroughFilters(t *testing.T) {
	a := newTestApp(t)
	sess := a.issue(a.createUser("drill-through@test.com", "secret1", roleEditor), false)
	cash, parent := seedMoney(t, a, sess)
	currencies := decodeJSON(t, a.do("GET", "/api/currencies", nil, sess.Token, ""))["data"].([]any)
	bank := apiID(t, a, sess, "/api/accounts", map[string]any{
		"name": "Bank", "type": "cash", "currency_id": currencies[0].(map[string]any)["id"],
	})
	child := apiID(t, a, sess, "/api/categories", map[string]any{
		"name": "Cafe", "type": "expense", "parentId": parent,
	})
	const day = "2024-01-15"
	create := func(body map[string]any) int64 {
		t.Helper()
		return apiID(t, a, sess, "/api/transactions", body)
	}
	transfer := func(from, to int64, category int64, fee string) int64 {
		t.Helper()
		body := map[string]any{
			"type": "transfer", "date": day,
			"payments": []map[string]any{{"account_id": from, "amount": "-20"}, {"account_id": to, "amount": "15"}},
		}
		if fee != "" {
			body["lines"] = flowIn("expense", from, category, fee, day)["lines"]
		}
		return create(body)
	}
	parentExpense := create(flowIn("expense", cash, parent, "5", day))
	childExpense := create(flowIn("expense", cash, child, "7", day))
	uncatExpense := create(flowBody("expense", cash, "11", day))
	income := create(flowBody("income", bank, "13", day))
	fee := transfer(cash, bank, child, "2")
	reverseFee := transfer(bank, cash, child, "3")
	feeFree := transfer(cash, bank, 0, "")
	uncatFee := transfer(cash, bank, 0, "4")

	fromCash := "&from_account_id=" + itoa(cash)
	toBank := "&to_account_id=" + itoa(bank)
	category := "&category_ids=" + itoa(parent)
	expanded := category + "&include_subcategories=true"
	fees := "&include_transfer_fees=true"
	for _, tc := range []struct {
		name, query string
		ids         []int64
		net         int
	}{
		{"both signed sides", "type=transfer" + fromCash + toBank, []int64{fee, feeFree, uncatFee}, -6},
		{"both sides required", "type=transfer" + fromCash + "&to_account_id=" + itoa(cash), nil, 0},
		{"receiving account", "type=income" + toBank, []int64{income}, 13},
		{"exact category by default", "type=expense" + fromCash + category, []int64{parentExpense}, -5},
		{"expanded without fees", "type=expense" + fromCash + expanded, []int64{parentExpense, childExpense}, -12},
		{"expanded including fees from payor", "type=expense" + fromCash + expanded + fees, []int64{parentExpense, childExpense, fee}, -14},
		{"fees also respect exact category", "type=expense" + fromCash + category + fees, []int64{parentExpense}, -5},
		{"all fees from payor", "type=expense" + fromCash + fees, []int64{parentExpense, childExpense, uncatExpense, fee, uncatFee}, -29},
		{"uncategorised lines only", "type=expense" + fromCash + fees + "&uncategorised=true", []int64{uncatExpense, uncatFee}, -15},
		{"uncategorised excludes transfers without lines", "type=transfer&uncategorised=true", []int64{uncatFee}, -4},
		{"fee flag does not change transfer filter", "type=transfer" + fees, []int64{fee, reverseFee, feeFree, uncatFee}, -9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := a.do("GET", "/api/transactions?"+tc.query, nil, sess.Token, "")
			list := decodeJSON(t, res)
			if res.StatusCode != http.StatusOK {
				t.Fatalf("list: %d %v", res.StatusCode, list)
			}
			var ids []int64
			for _, row := range list["data"].([]any) {
				ids = append(ids, int64(row.(map[string]any)["id"].(float64)))
			}
			slices.Sort(ids)
			if total := list["meta"].(map[string]any)["total"]; !slices.Equal(ids, tc.ids) || total != float64(len(tc.ids)) {
				t.Errorf("list ids = %v, total = %v, want %v", ids, total, tc.ids)
			}

			res = a.do("GET", "/api/transactions-day-totals?dates="+day+"&"+tc.query, nil, sess.Token, "")
			out := decodeJSON(t, res)
			if res.StatusCode != http.StatusOK {
				t.Fatalf("day totals: %d %v", res.StatusCode, out)
			}
			days := out["data"].([]any)
			if tc.net == 0 {
				if len(days) != 0 {
					t.Errorf("day totals = %v, want no days", days)
				}
				return
			}
			if len(days) != 1 {
				t.Fatalf("day totals = %v, want one day", days)
			}
			totals := days[0].(map[string]any)["totals"].([]any)
			if len(totals) != 1 || totals[0].(map[string]any)["amount"] != float64(tc.net) {
				t.Errorf("day totals = %v, want %d USD", totals, tc.net)
			}
		})
	}
}

func TestTransactionReportCategoryIntersection(t *testing.T) {
	a := newTestApp(t)
	sess := a.issue(a.createUser("report-category@test.com", "secret1", roleEditor), false)
	cash, parent := seedMoney(t, a, sess)
	currencies := decodeJSON(t, a.do("GET", "/api/currencies", nil, sess.Token, ""))["data"].([]any)
	bank := apiID(t, a, sess, "/api/accounts", map[string]any{
		"name": "Bank", "type": "cash", "currency_id": currencies[0].(map[string]any)["id"],
	})
	child := apiID(t, a, sess, "/api/categories", map[string]any{"name": "Cafe", "type": "expense", "parentId": parent})
	other := apiID(t, a, sess, "/api/categories", map[string]any{"name": "Other", "type": "expense"})
	const day = "2024-01-15"
	create := func(typ string, lines ...map[string]any) int64 {
		t.Helper()
		payments := []map[string]any{{"account_id": cash, "amount": "-25"}}
		if typ == "transfer" {
			payments = append(payments, map[string]any{"account_id": bank, "amount": "15"})
		}
		return apiID(t, a, sess, "/api/transactions", map[string]any{
			"type": typ, "date": day, "payments": payments, "lines": lines,
		})
	}
	rootLine := map[string]any{"category_id": parent, "amount": "3"}
	childLine := map[string]any{"category_id": child, "amount": "2"}
	otherLine := map[string]any{"category_id": other, "amount": "5"}
	uncatLine := map[string]any{"amount": "7"}
	expense := create("expense", childLine)
	splitExpense := create("expense", rootLine, otherLine) // satisfies each category filter, but on different lines
	fee := create("transfer", childLine, rootLine, otherLine, uncatLine)
	otherFee := create("transfer", rootLine, otherLine, uncatLine) // no line in the intersection

	click := "&category_ids=" + itoa(parent) + "&include_subcategories=true"
	report := "&report_category_ids[]=" + itoa(child) + "&report_category_ids[]=" + itoa(other)
	for _, tc := range []struct {
		name, filters string
		ids           []int64
		expense       int
	}{
		{"rollup and exact report categories", click + report, []int64{expense, fee}, 4},
		{"exact report categories without a clicked category", "&report_category_ids[]=" + itoa(child), []int64{expense, fee}, 4},
		{"no rollup on the report scope", "&category_ids=" + itoa(child) + "&include_subcategories=true&report_category_ids[]=" + itoa(parent), nil, 0},
		{"uncategorised cannot match a report category", "&uncategorised=true" + report, nil, 0},
		{"rollup without a report selection", click, []int64{expense, splitExpense, fee, otherFee}, 18},
		{"exact category without a report selection", "&category_ids=" + itoa(parent), []int64{splitExpense, fee, otherFee}, 14},
		{"uncategorised without a report selection", "&uncategorised=true", []int64{fee, otherFee}, 14},
		{"fee category filters must match the same line", click + "&uncategorised=true", nil, 0},
		{"all fees without category filters", "", []int64{expense, splitExpense, fee, otherFee}, 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			query := "type=expense&include_transfer_fees=true&from_account_id=" + itoa(cash) + tc.filters
			res := a.do("GET", "/api/transactions?with_summary=true&"+query, nil, sess.Token, "")
			list := decodeJSON(t, res)
			if res.StatusCode != http.StatusOK {
				t.Fatalf("list: %d %v", res.StatusCode, list)
			}
			var ids []int64
			for _, row := range list["data"].([]any) {
				tx := row.(map[string]any)
				id := int64(tx["id"].(float64))
				ids = append(ids, id)
				if id == fee && (tx["type"] != "transfer" || len(tx["lines"].([]any)) != 4) {
					t.Errorf("list should return the full transfer, got %v", tx)
				}
			}
			slices.Sort(ids)
			if total := list["meta"].(map[string]any)["total"]; !slices.Equal(ids, tc.ids) || total != float64(len(tc.ids)) {
				t.Errorf("list ids = %v, total = %v, want %v", ids, total, tc.ids)
			}
			if sum := list["summary"].(map[string]any)["expense"]; sum != float64(tc.expense) {
				t.Errorf("summary expense = %v, want %d", sum, tc.expense)
			}

			res = a.do("GET", "/api/transactions-day-totals?dates="+day+"&"+query, nil, sess.Token, "")
			out := decodeJSON(t, res)
			if res.StatusCode != http.StatusOK {
				t.Fatalf("day totals: %d %v", res.StatusCode, out)
			}
			days := out["data"].([]any)
			if tc.expense == 0 && len(days) == 0 {
				return
			}
			if len(days) != 1 {
				t.Fatalf("day totals = %v, want one day with %d USD net", days, -tc.expense)
			}
			totals := days[0].(map[string]any)["totals"].([]any)
			if len(totals) != 1 || totals[0].(map[string]any)["amount"] != float64(-tc.expense) {
				t.Errorf("day totals = %v, want %d USD", totals, -tc.expense)
			}
		})
	}
}
