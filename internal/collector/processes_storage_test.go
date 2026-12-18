package collector

import "testing"

func TestReadProcesses(t *testing.T) {
	info, err := ReadProcesses(5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(info.TopCPU) == 0 {
		t.Fatal("expected at least one process in TopCPU")
	}
	if len(info.TopCPU) > 5 {
		t.Fatalf("expected <= 5 TopCPU processes, got %d", len(info.TopCPU))
	}
	if len(info.TopMemory) > 5 {
		t.Fatalf("expected <= 5 TopMemory processes, got %d", len(info.TopMemory))
	}
}

func TestParseDuOutput(t *testing.T) {
	sample := "100\t/var/log\n500\t/var/lib\n999\t/var\n250\t/var/cache\n"
	dirs := parseDuOutput(sample, "/var", 2)
	if len(dirs) != 2 {
		t.Fatalf("expected 2 dirs, got %d", len(dirs))
	}
	if dirs[0].Path != "/var/lib" || dirs[0].Bytes != 500 {
		t.Fatalf("unexpected first dir: %+v", dirs[0])
	}
	if dirs[1].Path != "/var/cache" || dirs[1].Bytes != 250 {
		t.Fatalf("unexpected second dir: %+v", dirs[1])
	}
}
