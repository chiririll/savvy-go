//go:build integration

package integration

import (
	"net/http"
	"testing"

	"savvy-go/internal/auth"
)

func TestEnvelopesThroughTheAPI(t *testing.T) {
	a := newTestApp(t)
	sess := a.issue(a.createUser("env@test.com", "secret1", roleEditor), false)
	usd := apiID(t, a, sess, "/api/currencies",
		map[string]any{"code": "USD", "name": "US Dollar", "symbol": "$", "decimals": 2, "is_base": true, "rate": 1})
	cash := apiID(t, a, sess, "/api/accounts",
		map[string]any{"name": "Cash", "type": "cash", "currency_id": usd, "initial_balance": 100})
	save := apiID(t, a, sess, "/api/accounts",
		map[string]any{"name": "Savings", "type": "bank", "currency_id": usd, "initial_balance": 50})

	body := func(name string, amount any, accounts ...int64) map[string]any {
		var sources []map[string]any
		for _, id := range accounts {
			sources = append(sources, map[string]any{"account_id": id})
		}
		return map[string]any{
			"name": name, "targets": []map[string]any{{"currency_id": usd, "amount": amount}}, "sources": sources,
		}
	}

	status(t, a.do("POST", "/api/envelopes", body("", 10, cash), sess.Token, sess.CSRF),
		http.StatusUnprocessableEntity, "no name")
	status(t, a.do("POST", "/api/envelopes", body("Bad", "0.001", cash), sess.Token, sess.CSRF),
		http.StatusUnprocessableEntity, "too many decimals")

	first := apiID(t, a, sess, "/api/envelopes", body("Vacation", 120, cash, save))
	second := apiID(t, a, sess, "/api/envelopes", body("Laptop", 90, save))

	data := decodeJSON(t, a.do("GET", "/api/envelopes", nil, sess.Token, ""))["data"].(map[string]any)
	envs := data["envelopes"].([]any)
	if len(envs) != 2 {
		t.Fatalf("envelopes %v", envs)
	}
	vac := envs[0].(map[string]any)
	tg := vac["targets"].([]any)[0].(map[string]any)
	if tg["amount"].(float64) != 120 || tg["filled"].(float64) != 120 || tg["complete"] != true || vac["complete"] != true {
		t.Errorf("vacation %v", vac)
	}
	laptop := envs[1].(map[string]any)["targets"].([]any)[0].(map[string]any)
	if laptop["filled"].(float64) != 30 || laptop["complete"] != false {
		t.Errorf("laptop %v", laptop)
	}
	accts := data["accounts"].([]any)
	if len(accts) != 2 || accts[0].(map[string]any)["unassigned"].(float64) != 0 {
		t.Errorf("accounts %v", accts)
	}

	// Priority: the laptop first leaves the vacation short.
	res := a.do("POST", "/api/envelopes/reorder", map[string]any{"ids": []int64{second, first}}, sess.Token, sess.CSRF)
	status(t, res, http.StatusOK, "reorder")
	envs = decodeJSON(t, a.do("GET", "/api/envelopes", nil, sess.Token, ""))["data"].(map[string]any)["envelopes"].([]any)
	if int64(envs[0].(map[string]any)["id"].(float64)) != second || envs[1].(map[string]any)["complete"] != false {
		t.Errorf("after reorder %v", envs)
	}

	// A patch that sends only the closed flag keeps targets and sources.
	res = a.do("PATCH", "/api/envelopes/"+itoa(second), map[string]any{"closed": true}, sess.Token, sess.CSRF)
	got := decodeJSON(t, res)["data"].(map[string]any)
	if got["closed"] != true || len(got["targets"].([]any)) != 1 || len(got["sources"].([]any)) != 1 {
		t.Errorf("closed %v", got)
	}
	res = a.do("PATCH", "/api/envelopes/"+itoa(second), map[string]any{"name": "Laptop 2", "closed": false}, sess.Token, sess.CSRF)
	got = decodeJSON(t, res)["data"].(map[string]any)
	if got["closed"] != false || got["name"] != "Laptop 2" {
		t.Errorf("reopened %v", got)
	}

	status(t, a.do("GET", "/api/envelopes/999", nil, sess.Token, ""), http.StatusNotFound, "unknown envelope")
	status(t, a.do("DELETE", "/api/envelopes/"+itoa(first), nil, sess.Token, sess.CSRF), http.StatusNoContent, "delete")
	status(t, a.do("GET", "/api/envelopes/"+itoa(first), nil, sess.Token, ""), http.StatusNotFound, "deleted")
}

// Envelopes use the budgets permission, so a token without it is refused.
func TestEnvelopesNeedTheBudgetsPermission(t *testing.T) {
	a := newTestApp(t)
	u := a.createUser("envtok@test.com", "secret1", roleEditor)

	other, _ := a.issueGrant(u, auth.Grant{Permissions: []string{"transactions:read"}, AllSpaces: true}, nil)
	status(t, a.bearer("GET", "/api/envelopes", nil, other), http.StatusForbidden, "another resource")

	read, _ := a.issueGrant(u, auth.Grant{Permissions: []string{"budgets:read"}, AllSpaces: true}, nil)
	status(t, a.bearer("GET", "/api/envelopes", nil, read), http.StatusOK, "budgets:read")
	status(t, a.bearer("POST", "/api/envelopes/reorder", map[string]any{"ids": []int64{}}, read),
		http.StatusForbidden, "reorder needs write")
}
