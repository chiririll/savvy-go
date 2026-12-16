package auditlog

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"savvy-go/internal/audit"
)

func TestEntryWireShape(t *testing.T) {
	id := int64(7)
	row := audit.Entry{ID: id, At: time.Unix(0, 0).UTC(), EntityType: "transaction", Op: audit.OpUpdate}
	row.Source, row.TokenID, row.TokenLabel = audit.SourceAPI, &id, "test token"
	row.Before, row.After = json.RawMessage(`{"amount":1}`), json.RawMessage(`{"amount":2}`)
	const base = `"id":7,"at":"1970-01-01T00:00:00Z","source":"api","userId":null,"tokenId":7,"tokenLabel":"test token",` +
		`"entityType":"transaction","entityId":null,"op":"update","rolledBackBy":null`
	for _, tc := range []struct {
		name   string
		detail bool
		undo   error
		want   string
	}{
		{"list", false, nil, `{` + base + `,"rollbackable":true}`},
		{"detail", true, audit.ErrAlreadyRolledBack, `{` + base + `,"rollbackable":false,` +
			`"rollbackBlockedReason":"this change was already rolled back","before":{"amount":1},"after":{"amount":2}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := view(row, tc.undo, true, tc.detail)
			if err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(out)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(entryFields(t, b), entryFields(t, []byte(tc.want))) {
				t.Errorf("entry = %s, want %s", b, tc.want)
			}
		})
	}
}

func entryFields(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var fields map[string]any
	if err := json.Unmarshal(b, &fields); err != nil {
		t.Fatal(err)
	}
	return fields
}
