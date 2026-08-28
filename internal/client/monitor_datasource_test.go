package client

import (
	"encoding/json"
	"testing"
)

func TestMonitorDataSourceListUnmarshalArray(t *testing.T) {
	var got monitorDataSourceList
	if err := json.Unmarshal([]byte(`[{"id":1,"name":"prom"}]`), &got); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if len(got) != 1 || got[0].ID != 1 || got[0].Name != "prom" {
		t.Fatalf("unexpected result: %#v", got)
	}
}

func TestMonitorDataSourceListUnmarshalItemsWrapper(t *testing.T) {
	var got monitorDataSourceList
	if err := json.Unmarshal([]byte(`{"items":[{"id":2,"name":"vm"}],"total":1}`), &got); err != nil {
		t.Fatalf("unexpected error: %s", err)
	}

	if len(got) != 1 || got[0].ID != 2 || got[0].Name != "vm" {
		t.Fatalf("unexpected result: %#v", got)
	}
}
