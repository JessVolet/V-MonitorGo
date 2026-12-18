package core

import (
	"encoding/json"
	"testing"
)

func TestReadSysInfo(t *testing.T) {
	info, err := ReadSysInfo()
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	data, err := json.MarshalIndent(info, "", " ")
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	t.Logf("\n%s", string(data))
}
