package collector

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type BtrfsSubvolume struct {
	ID       int    `json:"id"`
	Gen      int    `json:"gen"`
	TopLevel int    `json:"top_level"`
	Path     string `json:"path"`
}

type DiskInfo struct {
	Device      string           `json:"device"`
	MountPoint  string           `json:"mount_point"`
	FSType      string           `json:"fs_type"`
	TotalGB     float64          `json:"total_gb"`
	UsedGB      float64          `json:"used_gb"`
	FreeGB      float64          `json:"free_gb"`
	UsedPercent float64          `json:"used_percent"`
	Subvolumes  []BtrfsSubvolume `json:"subvolumes,omitempty"`
}

func readBtrfsSubvolumes(mountPoint string) []BtrfsSubvolume {
	if _, err := exec.LookPath("btrfs"); err != nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "btrfs", "subvolume", "list", mountPoint).Output()
	if err != nil {
		return nil
	}

	var subs []BtrfsSubvolume
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		// Format: ID <id> gen <gen> top level <top> path <path>
		if len(fields) < 9 {
			continue
		}
		id, _ := strconv.Atoi(fields[1])
		gen, _ := strconv.Atoi(fields[3])
		top, _ := strconv.Atoi(fields[6])
		subs = append(subs, BtrfsSubvolume{
			ID:       id,
			Gen:      gen,
			TopLevel: top,
			Path:     fields[8],
		})
	}
	return subs
}

func ReadStorage() ([]DiskInfo, error) {
	crudo, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return nil, fmt.Errorf("error reading /proc/mounts: %w", err)
	}

	disks := make([]DiskInfo, 0)
	seen := make(map[string]bool)

	for _, line := range strings.Split(string(crudo), "\n") {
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

		var subvols []BtrfsSubvolume
		if fsType == "btrfs" {
			subvols = readBtrfsSubvolumes(mountPoint)
		}

		seen[device] = true
		disks = append(disks, DiskInfo{
			Device:      device,
			MountPoint:  mountPoint,
			FSType:      fsType,
			TotalGB:     BytesToGB(totalBytes),
			UsedGB:      BytesToGB(usedBytes),
			FreeGB:      BytesToGB(freeBytes),
			UsedPercent: usedPercent,
			Subvolumes:  subvols,
		})
	}

	return disks, nil
}

func RootDisk(disks []DiskInfo) *DiskInfo {
	for i := range disks {
		if disks[i].MountPoint == "/" {
			d := disks[i]
			d.Subvolumes = nil
			return &d
		}
	}
	if len(disks) > 0 {
		d := disks[0]
		d.Subvolumes = nil
		return &d
	}
	return nil
}
