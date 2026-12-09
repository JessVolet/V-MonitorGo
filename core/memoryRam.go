package core

import (
	"os"
	"fmt"
)

type Memory struct {
	MemTotal	float64 `json:"MemTotal"`
	MemFree		float64 `json:"MemFree"`
	MemAvailible float64 `json: "MemAvailible"`
	SwapTotal	float64 `json:"SwapTotal"`
	SwapFree	float64 `json:"SwapFree"`
}

func MemoryRead(typeMemory string) (Memory, error) {
	crudo, err := os.ReadFile("/proc/meminfo")
	if err != nil { return Memory{}, fmt.Errorf("Error: %w", err) }

	MemTotal, err := SearchOnList(string(crudo), "MemTotal:")
	if err != nil { return Memory{}, fmt.Errorf("Error: %w", err) }

	MemFree, err := SearchOnList(string(crudo), "MemFree:")
	if err != nil { return Memory{}, fmt.Errorf("Error: %w", err) }

	SwapTotal, err := SearchOnList(string(crudo), "SwapTotal:")
	if err != nil { return Memory{}, fmt.Errorf("Error: %w", err) }
	
	SwapFree, err := SearchOnList(string(crudo), "SwapFree:")
	if err != nil { return Memory{}, fmt.Errorf("Error: %w", err) }
	

	vars := []float64{MemTotal, MemFree, SwapTotal, SwapFree}

	if typeMemory == "MB" {
		for i := 0; i < len(vars); i++ {
			vars[i] = ConvertToMB(vars[i])
		}
	}

	if typeMemory == "GB" {
		for i := 0; i < len(vars); i++ {
			vars[i] = ConvertToGB(vars[i])
		}
	}

	MemAvailible := ((MemTotal - MemFree) / MemTotal) * 100

	results := Memory{
		MemTotal: vars[0],
		MemFree: vars[1],
		MemAvailible: MemAvailible,
		SwapTotal: vars[2],
		SwapFree: vars[3],
	}

	return results, nil
}

