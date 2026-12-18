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

func TestParseSizeOutput(t *testing.T) {
	rw, virt := parseSizeOutput("12kB (virtual 456MB)")
	if rw != 12000 || virt != 456000000 {
		t.Fatalf("expected (12000, 456000000), got (%d, %d)", rw, virt)
	}

	rw, virt = parseSizeOutput("2.5MB")
	if rw != 2500000 || virt != 0 {
		t.Fatalf("expected (2500000, 0), got (%d, %d)", rw, virt)
	}
}
