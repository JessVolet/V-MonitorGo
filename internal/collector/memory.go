package collector

import (
	"fmt"
	"os"
)

type MemoryInfo struct {
	TotalGB     float64 `json:"total_gb"`
	AvailableGB float64 `json:"available_gb"`
	UsedGB      float64 `json:"used_gb"`
	UsedPercent float64 `json:"used_percent"`
	SwapTotalGB float64 `json:"swap_total_gb"`
	SwapFreeGB  float64 `json:"swap_free_gb"`
}

func ReadMemory() (MemoryInfo, error) {
	crudo, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return MemoryInfo{}, fmt.Errorf("error reading /proc/meminfo: %w", err)
	}

	content := string(crudo)
	keys := []string{"MemTotal:", "MemAvailable:", "SwapTotal:", "SwapFree:"}
	vals := make([]float64, len(keys))

	for i, key := range keys {
		v, err := SearchOnList(content, key)
		if err != nil {
			return MemoryInfo{}, fmt.Errorf("error reading %s: %w", key, err)
		}
		vals[i] = v
	}

	totalGB := KiBToGB(vals[0])
	availableGB := KiBToGB(vals[1])
	usedGB := Round2(totalGB - availableGB)
	if usedGB < 0 {
		usedGB = 0
	}

	var usedPercent float64
	if totalGB > 0 {
		usedPercent = Round2((usedGB / totalGB) * 100)
	}

	return MemoryInfo{
		TotalGB:     totalGB,
		AvailableGB: availableGB,
		UsedGB:      usedGB,
		UsedPercent: usedPercent,
		SwapTotalGB: KiBToGB(vals[2]),
		SwapFreeGB:  KiBToGB(vals[3]),
	}, nil
}
