package mcpserver

import (
	"net/url"
	"testing"
)

// These helpers build the query of the REST call a tool makes, so what they let
// through is what reaches the route.
func TestQueryHelpersRefuseBadDatesValues(t *testing.T) {
	q := url.Values{}
	if err := setDate(q, "start_date", "2026-02-30x"); err == nil {
		t.Error("a malformed date was accepted")
	}
	if err := setDate(q, "start_date", "2026-02-01&x=1"); err == nil {
		t.Error("a date carrying another parameter was accepted")
	}
	if err := setEnum(q, "type", "expense&x=1", "expense", "income"); err == nil {
		t.Error("a value outside the allowed set was accepted")
	}
	if len(q) != 0 {
		t.Errorf("refused values reached the query: %v", q)
	}

	if err := firstErr(nil, setDate(q, "end_date", "2026-02-01"),
		setEnum(q, "type", "income", "expense", "income")); err != nil {
		t.Fatal(err)
	}
	if q.Get("end_date") != "2026-02-01" || q.Get("type") != "income" {
		t.Errorf("query = %v", q)
	}

	// Empty means not given.
	empty := url.Values{}
	if err := firstErr(setDate(empty, "d", ""), setEnum(empty, "e", "", "a")); err != nil || len(empty) != 0 {
		t.Errorf("empty values: %v %v", err, empty)
	}
}

func TestTransactionsQueryPassesTheSearchText(t *testing.T) {
	q, err := transactionsQuery(transactionsArgs{transactionFilters: transactionFilters{Query: "armchair & 1 879"}})
	if err != nil {
		t.Fatal(err)
	}
	if q.Get("q") != "armchair & 1 879" || len(q["q"]) != 1 {
		t.Errorf("q = %q", q["q"])
	}
	q, _ = transactionsQuery(transactionsArgs{})
	if _, ok := q["q"]; ok {
		t.Errorf("an empty search reached the query: %v", q)
	}
}

func TestQueryIDsSkipUnsetOnes(t *testing.T) {
	q := url.Values{}
	setID(q, "account_id", 0)
	setID(q, "category_id", -3)
	setIDs(q, "tag_ids", []int64{0, -1})
	if len(q) != 0 {
		t.Fatalf("unset ids reached the query: %v", q)
	}
	setID(q, "account_id", 7)
	setIDs(q, "tag_ids", []int64{3, 0, 5})
	if q.Get("account_id") != "7" || q.Get("tag_ids") != "3,5" {
		t.Errorf("query = %v", q)
	}
}

func TestTransactionsQueryPassesAccountsAndCurrencies(t *testing.T) {
	q, err := transactionsQuery(transactionsArgs{transactionFilters: transactionFilters{
		AccountIDs: []int64{1, 0, 2}, Currency: []string{"usd", " ", "JPY"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if q.Get("account_ids") != "1,2" || q.Get("currency") != "usd,JPY" {
		t.Errorf("account_ids = %q, currency = %q", q.Get("account_ids"), q.Get("currency"))
	}
	q, _ = transactionsQuery(transactionsArgs{})
	if _, ok := q["currency"]; ok {
		t.Errorf("an empty currency list reached the query: %v", q)
	}
}

func TestShapeRowsKeepsPickedFieldsAndExactMoney(t *testing.T) {
	tree, err := parseFields([]string{"id", " payments.accountId", "payments.amount", "lines"}, txFieldKeys)
	if err != nil {
		t.Fatal(err)
	}
	in := `{"data":[{"id":1,"description":"x","payments":[{"accountId":2,"account":{"name":"W"},"amount":12345678901234567}],` +
		`"lines":[{"seq":1,"category":{"id":3}}]}],"meta":{"total":1}}`
	out, err := shapeData(tree)([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"data":[{"id":1,"lines":[{"category":{"id":3},"seq":1}],"payments":[{"accountId":2,"amount":12345678901234567}]}],"meta":{"total":1}}`
	if string(out) != want {
		t.Errorf("got  %s\nwant %s", out, want)
	}
}

func TestParseFieldsRefusesUnknownAndMalformed(t *testing.T) {
	for _, bad := range []string{"nope", "payments.", "id&x=1", "../id"} {
		if _, err := parseFields([]string{bad}, txFieldKeys); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	if tree, err := parseFields(nil, nil); tree != nil || err != nil {
		t.Errorf("no fields: %v %v", tree, err)
	}
}

func TestShapeDataTakesOneObjectAndAnyKey(t *testing.T) {
	tree, err := parseFields([]string{"name", "currency.code"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := shapeData(tree)([]byte(`{"data":{"id":1,"name":"W","currency":{"code":"EUR","id":2}}}`))
	if err != nil || string(out) != `{"data":{"currency":{"code":"EUR"},"name":"W"}}` {
		t.Errorf("%s %v", out, err)
	}
}

func TestShapeDataKeepsAmpersands(t *testing.T) {
	tree, _ := parseFields([]string{"description"}, nil)
	out, err := shapeData(tree)([]byte(`{"data":[{"description":"a & <b>"}]}`))
	if err != nil || string(out) != `{"data":[{"description":"a & <b>"}]}` {
		t.Errorf("%s %v", out, err)
	}
}

func TestTransactionsQueryPassesTheExternalKey(t *testing.T) {
	q, err := transactionsQuery(transactionsArgs{transactionFilters: transactionFilters{ExternalID: "F6HDVMNQ-5105"}})
	if err != nil {
		t.Fatal(err)
	}
	if q.Get("external_id") != "F6HDVMNQ-5105" {
		t.Errorf("query = %v", q)
	}
	q, _ = transactionsQuery(transactionsArgs{})
	if q.Has("external_id") {
		t.Errorf("an unset key reached the query: %v", q)
	}
}
