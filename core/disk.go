package core

import (
	"fmt"
	"os"
	"strings"
	"syscall"
)

type Disk struct {
	Device      string  `json:"device"`
	MountPoint  string  `json:"mount_point"`
	FSType      string  `json:"fs_type"`
	TotalGB     float64 `json:"total_gb"`
	UsedGB      float64 `json:"used_gb"`
	FreeGB      float64 `json:"free_gb"`
	UsedPercent float64 `json:"used_percent"`
}

func DiskRead() ([]Disk, error) {
	crudo, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return nil, fmt.Errorf("Error reading /proc/mounts: %w", err)
	}

	var disks []Disk
	seen := make(map[string]bool)

	lines := strings.Split(string(crudo), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}

		device := fields[0]
		mountPoint := fields[1]
		fsType := fields[2]

		if !strings.HasPrefix(device, "/dev/") && mountPoint != "/" {
			continue
		}
		if seen[device] {
			continue
		}

		var stat syscall.Statfs_t
		if err := syscall.Statfs(mountPoint, &stat); err != nil {
			continue
		}

		totalBytes := stat.Blocks * uint64(stat.Bsize)
		if totalBytes == 0 {
			continue
		}

		freeBytes := stat.Bavail * uint64(stat.Bsize)
		usedBytes := totalBytes - (stat.Bfree * uint64(stat.Bsize))
		usedPercent := Round2((float64(usedBytes) / float64(totalBytes)) * 100)

		seen[device] = true
		disks = append(disks, Disk{
			Device:      device,
			MountPoint:  mountPoint,
			FSType:      fsType,
			TotalGB:     BytesToGB(totalBytes),
			UsedGB:      BytesToGB(usedBytes),
			FreeGB:      BytesToGB(freeBytes),
			UsedPercent: usedPercent,
		})
	}

	return disks, nil
}
