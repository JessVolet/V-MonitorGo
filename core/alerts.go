package core

import "v-monitor/config"

type Alerts struct {
	CPU  bool `json:"cpu"`
	RAM  bool `json:"ram"`
	Disk bool `json:"disk"`
	Any  bool `json:"any"`
}

func EvaluateAlerts(cfg config.Umbrals, cpu CPU, mem Memory, disks []Disk) Alerts {
	cpuAlert := cpu.UsagePercent >= cfg.CPUMax

	memoryMin := 100 - cfg.RAMMax
	ramAlert := mem.MemAvailible < memoryMin

	diskAlert := false
	for _, d := range disks {
		if d.UsedPercent >= cfg.DiskMax {
			diskAlert = true
			break
		}
	}

	return Alerts{
		CPU:  cpuAlert,
		RAM:  ramAlert,
		Disk: diskAlert,
		Any:  cpuAlert || ramAlert || diskAlert,
	}
}
