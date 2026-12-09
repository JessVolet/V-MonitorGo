package core

import (
	"testing"
	"encoding/json"
)

func TestMemoryRead(t *testing.T) {
	total, err := MemoryRead("MB")
	if err != nil { t.Fatalf("error: %v", err) }
	
	totalJson, err := json.MarshalIndent(total, "", " ")
	if err != nil { t.Fatalf("errir: %v", err) }

	t.Logf("\n%s", string(totalJson))
}
