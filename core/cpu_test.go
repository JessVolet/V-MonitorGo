package core

import (
	"encoding/json"
	"testing"
)

func TestCpuRead(t *testing.T) {
	cpu, err := CpuRead()
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	data, err := json.MarshalIndent(cpu, "", " ")
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	t.Logf("\n%s", string(data))
}
