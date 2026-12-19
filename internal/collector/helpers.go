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

type UptimeInfo struct {
	Days      int    `json:"days"`
	Hours     int    `json:"hours"`
	Minutes   int    `json:"minutes"`
	Seconds   int64  `json:"seconds"`
	Formatted string `json:"formatted"`
}

func parseUptimeSeconds(secs float64) UptimeInfo {
	total := int64(secs)
	if total < 0 {
		total = 0
	}
	days := int(total / 86400)
	hours := int((total % 86400) / 3600)
	minutes := int((total % 3600) / 60)

	formatted := fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	if days == 0 {
		formatted = fmt.Sprintf("%dh %dm", hours, minutes)
	}

	return UptimeInfo{
		Days:      days,
		Hours:     hours,
		Minutes:   minutes,
		Seconds:   total,
		Formatted: formatted,
	}
}

func ReadUptime() (UptimeInfo, error) {
	crudo, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return UptimeInfo{}, fmt.Errorf("can't read /proc/uptime: %w", err)
	}

	fields := strings.Fields(string(crudo))
	if len(fields) < 1 {
		return UptimeInfo{}, fmt.Errorf("invalid /proc/uptime format")
	}

	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return UptimeInfo{}, fmt.Errorf("invalid uptime value: %w", err)
	}

	return parseUptimeSeconds(secs), nil
}
