package collector

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type ContainerInfo struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Image         string     `json:"image"`
	State         string     `json:"state"`
	Status        string     `json:"status"`
	CPUPercent    float64    `json:"cpu_percent"`
	MemUsedBytes  uint64     `json:"mem_used_bytes"`
	MemLimitBytes uint64     `json:"mem_limit_bytes"`
	ExitedAt      *time.Time `json:"exited_at"`
}

type ContainersInfo struct {
	Runtime    string          `json:"runtime,omitempty"`
	Running    int             `json:"running"`
	Total      int             `json:"total"`
	Containers []ContainerInfo `json:"containers"`
}

type containerStats struct {
	cpuPercent    float64
	memUsedBytes  uint64
	memLimitBytes uint64
}

func parseSizeToBytes(s string) uint64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	units := []struct {
		suffix string
		mult   float64
	}{
		{"GiB", 1024 * 1024 * 1024},
		{"MiB", 1024 * 1024},
		{"KiB", 1024},
		{"GB", 1000 * 1000 * 1000},
		{"MB", 1000 * 1000},
		{"kB", 1000},
		{"KB", 1000},
		{"B", 1},
	}

	for _, u := range units {
		if strings.HasSuffix(s, u.suffix) {
			numStr := strings.TrimSpace(strings.TrimSuffix(s, u.suffix))
			if val, err := strconv.ParseFloat(numStr, 64); err == nil {
				return uint64(val * u.mult)
			}
			return 0
		}
	}
	return 0
}

func readContainerStats(bin string) map[string]containerStats {
	statsMap := make(map[string]containerStats)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, bin, "stats", "--no-stream", "--format", "{{.ID}}|{{.CPUPerc}}|{{.MemUsage}}").Output()
	if err != nil {
		return statsMap
	}

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		parts := strings.SplitN(line, "|", 3)
		if len(parts) < 3 {
			continue
		}

		cpuStr := strings.TrimSuffix(strings.TrimSpace(parts[1]), "%")
		cpuVal, _ := strconv.ParseFloat(cpuStr, 64)

		var memUsed, memLimit uint64
		memParts := strings.SplitN(parts[2], "/", 2)
		if len(memParts) == 2 {
			memUsed = parseSizeToBytes(memParts[0])
			memLimit = parseSizeToBytes(memParts[1])
		}

		statsMap[parts[0]] = containerStats{
			cpuPercent:    Round2(cpuVal),
			memUsedBytes:  memUsed,
			memLimitBytes: memLimit,
		}
	}
	return statsMap
}

func readExitedAt(bin, id string) *time.Time {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, bin, "inspect", "--format", "{{.State.FinishedAt}}", id).Output()
	if err != nil {
		return nil
	}

	raw := strings.TrimSpace(string(out))
	if raw == "" {
		return nil
	}

	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil || t.IsZero() || t.Year() <= 1970 {
		return nil
	}
	return &t
}

func ReadContainers() ContainersInfo {
	info := ContainersInfo{
		Containers: make([]ContainerInfo, 0),
	}

	runtimeBin := ""
	for _, bin := range []string{"docker", "podman"} {
		if _, err := exec.LookPath(bin); err == nil {
			runtimeBin = bin
			break
		}
	}
	if runtimeBin == "" {
		return info
	}

	info.Runtime = runtimeBin

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, runtimeBin, "ps", "-a", "--format", "{{.ID}}|{{.Names}}|{{.Image}}|{{.State}}|{{.Status}}").Output()
	if err != nil {
		return info
	}

	statsMap := readContainerStats(runtimeBin)
	running := 0

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 5 {
			continue
		}

		c := ContainerInfo{
			ID:     parts[0],
			Name:   parts[1],
			Image:  parts[2],
			State:  strings.ToLower(parts[3]),
			Status: parts[4],
		}

		if st, ok := statsMap[c.ID]; ok {
			c.CPUPercent = st.cpuPercent
			c.MemUsedBytes = st.memUsedBytes
			c.MemLimitBytes = st.memLimitBytes
		}

		if c.State == "running" {
			running++
		} else {
			c.ExitedAt = readExitedAt(runtimeBin, c.ID)
		}

		info.Containers = append(info.Containers, c)
	}

	info.Running = running
	info.Total = len(info.Containers)
	return info
}
