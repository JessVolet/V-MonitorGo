package collector

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type StaticInfo struct {
	Hostname  string    `json:"hostname"`
	OS        string    `json:"os"`
	Kernel    string    `json:"kernel"`
	CPUModel  string    `json:"cpu_model"`
	Hardware  string    `json:"hardware"`
	UpdatedAt time.Time `json:"updated_at"`
}

func readCPUModel() string {
	crudo, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return "Unknown"
	}

	for _, line := range strings.Split(string(crudo), "\n") {
		if strings.HasPrefix(line, "model name") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return "Unknown"
}

func readHardware() string {
	paths := []string{
		"/sys/class/dmi/id/product_name",
		"/sys/class/dmi/id/product_version",
		"/sys/class/dmi/id/board_name",
	}
	for _, p := range paths {
		if data, err := os.ReadFile(p); err == nil {
			val := strings.TrimSpace(string(data))
			if val != "" && val != "To be filled by O.E.M." {
				return val
			}
		}
	}
	return "Unknown"
}

func ReadStatic() (StaticInfo, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return StaticInfo{}, fmt.Errorf("error reading hostname: %w", err)
	}

	osRelease, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return StaticInfo{}, fmt.Errorf("error reading /etc/os-release: %w", err)
	}
	osName, err := SearchStringOnList(string(osRelease), "PRETTY_NAME")
	if err != nil {
		osName = "Linux"
	}

	kernelCrudo, err := os.ReadFile("/proc/version")
	if err != nil {
		return StaticInfo{}, fmt.Errorf("error reading /proc/version: %w", err)
	}
	var kernel string
	if fields := strings.Fields(string(kernelCrudo)); len(fields) >= 3 {
		kernel = strings.Join(fields[:3], " ")
	}

	return StaticInfo{
		Hostname:  hostname,
		OS:        osName,
		Kernel:    kernel,
		CPUModel:  readCPUModel(),
		Hardware:  readHardware(),
		UpdatedAt: time.Now(),
	}, nil
}
