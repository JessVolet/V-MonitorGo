package collector

import "testing"

func TestCleanContainerStatus(t *testing.T) {
	got := cleanContainerStatus("Exited (0) 292 years ago")
	if got != "Exited (0)" {
		t.Fatalf("expected %q, got %q", "Exited (0)", got)
	}

	got = cleanContainerStatus("Up 2 minutes")
	if got != "Up 2 minutes" {
		t.Fatalf("expected %q, got %q", "Up 2 minutes", got)
	}
}
