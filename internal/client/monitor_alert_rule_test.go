package client

import (
	"encoding/json"
	"testing"
)

func TestMonitorAlertRuleListUnmarshalArray(t *testing.T) {
	var got monitorAlertRuleList
	if err := json.Unmarshal([]byte(`[{"id":1,"name":"cpu"}]`), &got); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if len(got) != 1 || got[0].ID != 1 || got[0].Name != "cpu" {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestMonitorAlertRuleListUnmarshalItemsWrapper(t *testing.T) {
	var got monitorAlertRuleList
	if err := json.Unmarshal([]byte(`{"items":[{"id":2,"name":"memory"}],"total":1}`), &got); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if len(got) != 1 || got[0].ID != 2 || got[0].Name != "memory" {
		t.Fatalf("unexpected result: %#v", got)
	}
}
