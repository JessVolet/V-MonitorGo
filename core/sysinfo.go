package core

import (
	"os"
	"fmt"
	"strings"
)

type SysInfo struct {
	Hostname	string `json:"Hostname"`
	OS		string `json:"OS"`
	Kernel	string `json:"Kernel"`
	Uptime	string `json:"Uptime"`
}

func ReadSysInfo() (SysInfo, error) {
	Hostname, err := os.Hostname()
	if err != nil { return SysInfo{}, fmt.Errorf("Error: %w", err) }

	OperativeSystemCrudo, err := os.ReadFile("/etc/os-release")
	if err != nil { return SysInfo{}, fmt.Errorf("Error: %w", err) }
	OperativeSystem, err := SearchStringOnList(string(OperativeSystemCrudo), "PRETTY_NAME")
	if err != nil { return SysInfo{}, fmt.Errorf("Error: %w", err) }
	
	var uptime string
	uptimecrud, err := Uptime()
	if err != nil {
		fmt.Printf("Failed to read: %v\n", err)
	}else{
		uptime = fmt.Sprintf("Hours: %d | Minuts: %d", uptimecrud[0], uptimecrud[1])
	}

	KernerCrud, err := os.ReadFile("/proc/version")
	if err != nil { return SysInfo{}, fmt.Errorf("Error: %w", err) }
	var KernelV string
	resultK := strings.Fields(string(KernerCrud))
	if len(resultK) >= 3 {
		KernelV = strings.Join(resultK[:3], " ")
	}

	results := SysInfo{
		Hostname: Hostname,
		OS: OperativeSystem,
		Kernel: KernelV,
		Uptime: uptime,
	}
	return results, nil
	
}