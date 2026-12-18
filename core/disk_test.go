package core

import (
	"encoding/json"
	"testing"
)

func TestDiskRead(t *testing.T) {
	disks, err := DiskRead()
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	data, err := json.MarshalIndent(disks, "", " ")
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	t.Logf("\n%s", string(data))
}
