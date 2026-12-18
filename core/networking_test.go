package core

import (
	"encoding/json"
	"testing"
)

func TestNetworkingRead(t *testing.T) {
	nets, err := NetworkingRead()
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	data, err := json.MarshalIndent(nets, "", " ")
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	t.Logf("\n%s", string(data))
}
