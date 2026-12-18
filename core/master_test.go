package core

import (
	"encoding/json"
	"testing"
	"v-monitor/config"
)

func TestMonitorCollect(t *testing.T) {
	cfg := config.Config{
		IntervalS:       5,
		StaticIntervalS: 7200,
		HTTPPort:        ":8080",
		Umbrals: config.Umbrals{
			CPUMax:  85.0,
			RAMMax:  20.0,
			DiskMax: 90.0,
		},
	}

	m := NewMonitor(cfg)
	m.CollectStatic()
	m.CollectDynamic()

	snap := m.Snapshot()
	if snap.Static.Hostname == "" {
		t.Fatal("expected hostname to be populated")
	}
	if snap.Dynamic.CPU.Cores <= 0 {
		t.Fatal("expected CPU cores > 0")
	}

	data, err := json.MarshalIndent(snap, "", " ")
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	t.Logf("\n%s", string(data))
}
