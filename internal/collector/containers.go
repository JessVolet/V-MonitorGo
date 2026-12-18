package collector

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type ContainerInfo struct {
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	Image            string     `json:"image"`
	State            string     `json:"state"`
	Status           string     `json:"status"`
	CPUPercent       float64    `json:"cpu_percent"`
	MemUsedBytes     uint64     `json:"mem_used_bytes"`
	MemLimitBytes    uint64     `json:"mem_limit_bytes"`
	DiskRWBytes      *uint64    `json:"disk_rw_bytes,omitempty"`
	DiskVirtualBytes *uint64    `json:"disk_virtual_bytes,omitempty"`
	ExitedAt         *time.Time `json:"exited_at"`
	runtimeBin       string
	socketURL        string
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

func parseSizeOutput(raw string) (rw uint64, virtual uint64) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, 0
	}

	if idx := strings.Index(raw, "(virtual "); idx != -1 {
		rwPart := strings.TrimSpace(raw[:idx])
		virtPart := strings.TrimSpace(strings.TrimSuffix(raw[idx+len("(virtual "):], ")"))
		return parseSizeToBytes(rwPart), parseSizeToBytes(virtPart)
	}
	return parseSizeToBytes(raw), 0
}

func ReadContainerSize(bin string, socketURL string, id string) (rw uint64, virtual uint64, ok bool) {
	if bin == "" || id == "" {
		return 0, 0, false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	out, err := containerCmd(ctx, bin, socketURL, "ps", "-a", "--size", "--filter", "id="+id, "--format", "{{.Size}}").Output()
	if err != nil {
		return 0, 0, false
	}

	line := strings.TrimSpace(strings.Split(strings.TrimSpace(string(out)), "\n")[0])
	if line == "" {
		return 0, 0, false
	}

	rw, virtual = parseSizeOutput(line)
	return rw, virtual, true
}

func cleanContainerStatus(status string) string {
	status = strings.ReplaceAll(status, " 292 years ago", "")
	return strings.TrimSpace(status)
}

func containerCmd(ctx context.Context, bin string, socketURL string, args ...string) *exec.Cmd {
	if socketURL != "" {
		args = append([]string{"--url", socketURL}, args...)
	}
	return exec.CommandContext(ctx, bin, args...)
}

func readContainerStats(bin string, socketURL string) map[string]containerStats {
	statsMap := make(map[string]containerStats)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	out, err := containerCmd(ctx, bin, socketURL, "stats", "--no-stream", "--format", "{{.ID}}|{{.CPUPerc}}|{{.MemUsage}}").Output()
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

func readExitedAt(bin string, socketURL string, id string) *time.Time {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	out, err := containerCmd(ctx, bin, socketURL, "inspect", "--format", "{{.State.FinishedAt}}", id).Output()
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

func collectFromRuntime(bin string, socketURL string) []ContainerInfo {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	out, err := containerCmd(ctx, bin, socketURL, "ps", "-a", "--format", "{{.ID}}|{{.Names}}|{{.Image}}|{{.State}}|{{.Status}}").Output()
	if err != nil {
		return nil
	}

	statsMap := readContainerStats(bin, socketURL)
	result := make([]ContainerInfo, 0)

	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 5 {
			continue
		}

		c := ContainerInfo{
			ID:         parts[0],
			Name:       parts[1],
			Image:      parts[2],
			State:      strings.ToLower(parts[3]),
			Status:     cleanContainerStatus(parts[4]),
			runtimeBin: bin,
			socketURL:  socketURL,
		}

		if st, ok := statsMap[c.ID]; ok {
			c.CPUPercent = st.cpuPercent
			c.MemUsedBytes = st.memUsedBytes
			c.MemLimitBytes = st.memLimitBytes
		}

		if c.State != "running" {
			c.ExitedAt = readExitedAt(bin, socketURL, c.ID)
		}

		result = append(result, c)
	}

	return result
}

func ReadContainers() ContainersInfo {
	info := ContainersInfo{
		Containers: make([]ContainerInfo, 0),
	}

	hasDocker := false
	if _, err := exec.LookPath("docker"); err == nil {
		hasDocker = true
	}
	hasPodman := false
	if _, err := exec.LookPath("podman"); err == nil {
		hasPodman = true
	}
	if !hasDocker && !hasPodman {
		return info
	}

	seen := make(map[string]bool)
	appendUnique := func(list []ContainerInfo) {
		for _, c := range list {
			if seen[c.ID] {
				continue
			}
			seen[c.ID] = true
			info.Containers = append(info.Containers, c)
		}
	}

	if hasDocker {
		info.Runtime = "docker"
		appendUnique(collectFromRuntime("docker", ""))
	} else if hasPodman {
		info.Runtime = "podman"
		appendUnique(collectFromRuntime("podman", ""))
	}

	// When running as root, also check active rootless Podman user sockets
	if os.Geteuid() == 0 && hasPodman {
		if sockets, err := filepath.Glob("/run/user/*/podman/podman.sock"); err == nil {
			for _, sock := range sockets {
				list := collectFromRuntime("podman", "unix://"+sock)
				if len(list) > 0 && info.Runtime == "" {
					info.Runtime = "podman"
				}
				appendUnique(list)
			}
		}
	}

	running := 0
	for _, c := range info.Containers {
		if c.State == "running" {
			running++
		}
	}
	info.Running = running
	info.Total = len(info.Containers)
	return info
}
