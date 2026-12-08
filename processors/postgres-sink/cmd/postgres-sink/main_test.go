package main

import (
	"strings"
	"testing"
)

func TestGetUpsertQueryKeysRowsByEventID(t *testing.T) {
	oldTable, oldMode := quotedTable, conflictMode
	quotedTable = `"events"`
	defer func() { quotedTable, conflictMode = oldTable, oldMode }()

	for _, mode := range []string{"ignore", "update", "update-if-newer"} {
		t.Run(mode, func(t *testing.T) {
			conflictMode = mode
			query := getUpsertQuery()
			if !strings.Contains(query, "INSERT INTO \"events\" (event_id, id,") {
				t.Fatalf("query does not insert event identity: %s", query)
			}
			if !strings.Contains(query, "ON CONFLICT (event_id)") {
				t.Fatalf("query does not conflict on event_id: %s", query)
			}
			if strings.Contains(query, "ON CONFLICT (id)") {
				t.Fatalf("query still treats TOID as unique: %s", query)
			}
		})
	}
}

func TestExtractEventID(t *testing.T) {
	tests := []struct {
		name  string
		event map[string]interface{}
		want  string
	}{
		{name: "top level", event: map[string]interface{}{"event_id": "raw-id"}, want: "raw-id"},
		{name: "snake case metadata", event: map[string]interface{}{"meta": map[string]interface{}{"event_id": "proto-id"}}, want: "proto-id"},
		{name: "protobuf JSON metadata", event: map[string]interface{}{"meta": map[string]interface{}{"eventId": "json-id"}}, want: "json-id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractEventID(tt.event); got != tt.want {
				t.Fatalf("extractEventID() = %q, want %q", got, tt.want)
			}
		})
	}
}
