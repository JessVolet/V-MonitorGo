package collector

import (
	"fmt"
	"time"
	"v-monitor/config"
)

type AlertItem struct {
	Metric    string  `json:"metric"`
	Severity  string  `json:"severity"`
	Message   string  `json:"message"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
}

type AlertsInfo struct {
	ActiveCount int         `json:"active_count"`
	CPU         bool        `json:"cpu"`
	RAM         bool        `json:"ram"`
	Disk        bool        `json:"disk"`
	Any         bool        `json:"any"`
	Items       []AlertItem `json:"items"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

func EvaluateAlerts(cfg config.Umbrals, cpu CPUInfo, mem MemoryInfo, disks []DiskInfo) AlertsInfo {
	items := make([]AlertItem, 0)

	cpuAlert := cpu.UsagePercent >= cfg.CPUMax
	if cpuAlert {
		items = append(items, AlertItem{
			Metric:    "cpu",
			Severity:  "critical",
			Message:   fmt.Sprintf("CPU usage at %.2f%% (threshold %.2f%%)", cpu.UsagePercent, cfg.CPUMax),
			Value:     cpu.UsagePercent,
			Threshold: cfg.CPUMax,
		})
	}

	ramAlert := false
	if mem.TotalGB > 0 {
		availablePercent := Round2((mem.AvailableGB / mem.TotalGB) * 100)
		if availablePercent < cfg.RAMMax {
			ramAlert = true
			items = append(items, AlertItem{
				Metric:    "ram",
				Severity:  "critical",
				Message:   fmt.Sprintf("Available RAM at %.2f%% (minimum %.2f%%)", availablePercent, cfg.RAMMax),
				Value:     availablePercent,
				Threshold: cfg.RAMMax,
			})
		}
	}

	diskAlert := false
	for _, d := range disks {
		if d.UsedPercent >= cfg.DiskMax {
			diskAlert = true
			items = append(items, AlertItem{
				Metric:    "disk",
				Severity:  "warning",
				Message:   fmt.Sprintf("Disk %s at %.2f%% (threshold %.2f%%)", d.MountPoint, d.UsedPercent, cfg.DiskMax),
				Value:     d.UsedPercent,
				Threshold: cfg.DiskMax,
			})
		}
	}

	return AlertsInfo{
		ActiveCount: len(items),
		CPU:         cpuAlert,
		RAM:         ramAlert,
		Disk:        diskAlert,
		Any:         len(items) > 0,
		Items:       items,
		UpdatedAt:   time.Now(),
	}
}
