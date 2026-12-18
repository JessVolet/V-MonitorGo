package core

import (
	"fmt"
	"os"
)

type Memory struct {
	MemTotal     float64 `json:"MemTotal"`
	MemFree      float64 `json:"MemFree"`
	MemAvailable float64 `json:"MemAvailable"`
	SwapTotal    float64 `json:"SwapTotal"`
	SwapFree     float64 `json:"SwapFree"`
}

func MemoryRead(typeMemory string) (Memory, error) {
	crudo, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return Memory{}, fmt.Errorf("Error: %w", err)
	}

	keys := []string{"MemTotal:", "MemFree:", "MemAvailable:", "SwapTotal:", "SwapFree:"}
	vars := make([]float64, len(keys))

	for i, key := range keys {
		val, err := SearchOnList(string(crudo), key)
		if err != nil {
			return Memory{}, fmt.Errorf("Error: %w", err)
		}
		vars[i] = val
	}

	for i := range vars {
		switch typeMemory {
		case "MB":
			vars[i] = ConvertToMB(vars[i])
		case "GB":
			vars[i] = ConvertToGB(vars[i])
		default:
			vars[i] = Round2(vars[i])
		}
	}

	return Memory{
		MemTotal:     vars[0],
		MemFree:      vars[1],
		MemAvailable: vars[2],
		SwapTotal:    vars[3],
		SwapFree:     vars[4],
	}, nil
}
