package core

import (
	"encoding/json"
	"testing"
)

func TestContainersRead(t *testing.T) {
	info := ContainersRead()
	data, err := json.MarshalIndent(info, "", " ")
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	t.Logf("\n%s", string(data))
}
