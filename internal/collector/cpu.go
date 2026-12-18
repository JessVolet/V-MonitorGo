package collector

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type CPUInfo struct {
	UsagePercent float64  `json:"usage_percent"`
	Cores        int      `json:"cores"`
	Load1        float64  `json:"load_1"`
	Load5        float64  `json:"load_5"`
	Load15       float64  `json:"load_15"`
	TemperatureC *float64 `json:"temperature_c"`
}

func readCPUTimes() (idle uint64, total uint64, err error) {
	crudo, err := os.ReadFile("/proc/stat")
	if err != nil {
		return 0, 0, fmt.Errorf("error reading /proc/stat: %w", err)
	}

	for _, line := range strings.Split(string(crudo), "\n") {
		if strings.HasPrefix(line, "cpu ") {
			fields := strings.Fields(line)
			if len(fields) < 5 {
				return 0, 0, fmt.Errorf("invalid /proc/stat cpu line")
			}

			for i := 1; i < len(fields); i++ {
				val, err := strconv.ParseUint(fields[i], 10, 64)
				if err != nil {
					return 0, 0, fmt.Errorf("error parsing cpu field: %w", err)
				}
				total += val
				if i == 4 || i == 5 {
					idle += val
				}
			}
			return idle, total, nil
		}
	}

	return 0, 0, fmt.Errorf("cpu line not found in /proc/stat")
}

func readLoadAvg() (float64, float64, float64, error) {
	crudo, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0, 0, 0, fmt.Errorf("error reading /proc/loadavg: %w", err)
	}

	fields := strings.Fields(string(crudo))
	if len(fields) < 3 {
		return 0, 0, 0, fmt.Errorf("invalid /proc/loadavg format")
	}

	l1, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0, 0, 0, err
	}
	l5, err := strconv.ParseFloat(fields[1], 64)
	if err != nil {
		return 0, 0, 0, err
	}
	l15, err := strconv.ParseFloat(fields[2], 64)
	if err != nil {
		return 0, 0, 0, err
	}

	return Round2(l1), Round2(l5), Round2(l15), nil
}

func readCPUTemp() *float64 {
	patterns := []string{
		"/sys/class/thermal/thermal_zone*/temp",
		"/sys/class/hwmon/hwmon*/temp*_input",
	}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		for _, path := range matches {
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			milli, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
			if err != nil || milli <= 0 {
				continue
			}
			temp := Round2(milli / 1000.0)
			return &temp
		}
	}

	return nil
}

func ReadCPU() (CPUInfo, error) {
	idle1, total1, err := readCPUTimes()
	if err != nil {
		return CPUInfo{}, err
	}

	time.Sleep(200 * time.Millisecond)

	idle2, total2, err := readCPUTimes()
	if err != nil {
		return CPUInfo{}, err
	}

	totalDelta := float64(total2 - total1)
	idleDelta := float64(idle2 - idle1)

	var usage float64
	if totalDelta > 0 {
		usage = Round2(((totalDelta - idleDelta) / totalDelta) * 100)
	}

	l1, l5, l15, err := readLoadAvg()
	if err != nil {
		return CPUInfo{}, err
	}

	return CPUInfo{
		UsagePercent: usage,
		Cores:        runtime.NumCPU(),
		Load1:        l1,
		Load5:        l5,
		Load15:       l15,
		TemperatureC: readCPUTemp(),
	}, nil
}
