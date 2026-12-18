package collector

import (
	"context"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ProcessInfo struct {
	PID        int     `json:"pid"`
	User       string  `json:"user"`
	Name       string  `json:"name"`
	CPUPercent float64 `json:"cpu_percent"`
	MemPercent float64 `json:"mem_percent"`
	MemMB      float64 `json:"mem_mb"`
}

type ProcessesInfo struct {
	TopCPU    []ProcessInfo `json:"top_cpu"`
	TopMemory []ProcessInfo `json:"top_memory"`
	UpdatedAt time.Time     `json:"updated_at"`
}

func ReadProcesses(limit int) (ProcessesInfo, error) {
	if limit <= 0 {
		limit = 10
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "ps", "-eo", "pid,user,pcpu,pmem,rss,comm", "--no-headers").Output()
	if err != nil {
		return ProcessesInfo{}, fmt.Errorf("error running ps: %w", err)
	}

	procs := make([]ProcessInfo, 0)
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}

		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		cpuPct, _ := strconv.ParseFloat(fields[2], 64)
		memPct, _ := strconv.ParseFloat(fields[3], 64)
		rssKiB, _ := strconv.ParseFloat(fields[4], 64)
		name := strings.Join(fields[5:], " ")

		procs = append(procs, ProcessInfo{
			PID:        pid,
			User:       fields[1],
			Name:       name,
			CPUPercent: Round2(cpuPct),
			MemPercent: Round2(memPct),
			MemMB:      Round2(rssKiB / 1024),
		})
	}

	topCPU := make([]ProcessInfo, len(procs))
	copy(topCPU, procs)
	sort.Slice(topCPU, func(i, j int) bool {
		return topCPU[i].CPUPercent > topCPU[j].CPUPercent
	})
	if len(topCPU) > limit {
		topCPU = topCPU[:limit]
	}

	topMem := make([]ProcessInfo, len(procs))
	copy(topMem, procs)
	sort.Slice(topMem, func(i, j int) bool {
		return topMem[i].MemMB > topMem[j].MemMB
	})
	if len(topMem) > limit {
		topMem = topMem[:limit]
	}

	return ProcessesInfo{
		TopCPU:    topCPU,
		TopMemory: topMem,
		UpdatedAt: time.Now(),
	}, nil
}
