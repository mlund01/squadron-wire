package protocol

import (
	"encoding/json"
	"testing"
)

func TestSyncVariablesPayloadRetainsSensitivity(t *testing.T) {
	original := SyncVariablesPayload{Values: map[string]WorkspaceRuntimeVariable{
		"region":  {Value: "west", Secret: false},
		"api_key": {Value: "example", Secret: true},
	}}
	encoded, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}
	var decoded SyncVariablesPayload
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Values["region"] != original.Values["region"] || decoded.Values["api_key"] != original.Values["api_key"] {
		t.Fatal("variable value or sensitivity lost during round trip")
	}
}
