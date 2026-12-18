package collector

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func Round2(val float64) float64 {
	return math.Round(val*100) / 100
}

func KiBToGB(kib float64) float64 {
	return Round2(kib / (1024 * 1024))
}

func BytesToMB(bytes uint64) float64 {
	return Round2(float64(bytes) / (1024 * 1024))
}

func BytesToGB(bytes uint64) float64 {
	return Round2(float64(bytes) / (1024 * 1024 * 1024))
}

func SearchOnList(content string, search string) (float64, error) {
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, search) {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				return 0, fmt.Errorf("invalid format for %s", search)
			}
			return strconv.ParseFloat(fields[1], 64)
		}
	}
	return 0, fmt.Errorf("key not found: %s", search)
}

func SearchStringOnList(content string, key string) (string, error) {
	prefix := key + "="
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, prefix) {
			value := strings.TrimPrefix(line, prefix)
			return strings.Trim(value, "\""), nil
		}
	}
	return "", fmt.Errorf("key not found: %s", key)
}

func ReadUptime() ([2]int, error) {
	crudo, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return [2]int{}, fmt.Errorf("can't read /proc/uptime: %w", err)
	}

	fields := strings.Fields(string(crudo))
	if len(fields) < 1 {
		return [2]int{}, fmt.Errorf("invalid /proc/uptime format")
	}

	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return [2]int{}, fmt.Errorf("invalid uptime value: %w", err)
	}

	total := int(secs)
	return [2]int{total / 3600, (total % 3600) / 60}, nil
}
