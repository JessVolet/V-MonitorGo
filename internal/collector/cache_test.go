package collector

import (
	"encoding/json"
	"testing"
	"v-monitor/config"
)

func TestCacheCollect(t *testing.T) {
	cfg := config.Config{
		IntervalS:       5,
		StaticIntervalS: 7200,
		HTTPPort:        ":61208",
		Umbrals: config.Umbrals{
			CPUMax:  85.0,
			RAMMax:  20.0,
			DiskMax: 90.0,
		},
	}

	c := NewCache(cfg)
	c.CollectStatic()
	c.CollectStorage()
	c.CollectContainers()
	c.CollectFast()

	snap := c.All()
	if snap.Static.Hostname == "" {
		t.Fatal("expected hostname to be populated")
	}
	if snap.Overview.CPU.Cores <= 0 {
		t.Fatal("expected CPU cores > 0")
	}
	if snap.Overview.Memory.TotalGB <= 0 {
		t.Fatal("expected memory total_gb > 0")
	}
	if snap.Overview.Memory.AvailableGB > snap.Overview.Memory.TotalGB {
		t.Fatalf("expected available_gb <= total_gb, got %.2f > %.2f",
			snap.Overview.Memory.AvailableGB, snap.Overview.Memory.TotalGB)
	}

	data, err := json.MarshalIndent(snap, "", " ")
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	t.Logf("\n%s", string(data))
}
