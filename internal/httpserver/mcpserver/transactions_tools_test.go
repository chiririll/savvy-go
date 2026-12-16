package mcpserver

import (
	"encoding/json"
	"testing"
)

func TestListTransactionsToolSchema(t *testing.T) {
	tool := listedTools(t, "transactions:read")["list_transactions"]
	if tool == nil {
		t.Fatal("list_transactions is missing")
	}
	raw, err := json.Marshal(tool.InputSchema)
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Required   []string `json:"required"`
		Properties map[string]struct {
			Description string `json:"description"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	if len(schema.Required) != 1 || schema.Required[0] != "space_id" {
		t.Errorf("required = %v, want only space_id", schema.Required)
	}
	keys := []string{
		"space_id", "start_date", "end_date", "type", "status", "account_id", "account_ids", "currency", "category_ids",
		"tag_ids", "q", "external_id", "sort_by", "sort_direction", "page", "per_page", "with_summary", "fields",
	}
	if len(schema.Properties) != len(keys) {
		t.Errorf("schema has %d properties, want %d", len(schema.Properties), len(keys))
	}
	for _, key := range keys {
		if schema.Properties[key].Description == "" {
			t.Errorf("missing top-level property or description for %q", key)
		}
	}
}

func TestTransactionFieldPickerAcceptsAllResponseKeys(t *testing.T) {
	keys := []string{
		"id", "type", "description", "date", "status", "recurringTransactionId", "externalSource", "externalId", "externalMatches",
		"amount", "rowAmount", "receivedAmount", "difference", "actions", "restrictions", "payments", "lines", "tags", "createdAt",
	}
	if len(txFieldKeys) != len(keys) {
		t.Errorf("unexpected field keys: %v", txFieldKeys)
	}
	if _, err := parseFields(keys, txFieldKeys); err != nil {
		t.Fatal(err)
	}
}
