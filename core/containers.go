package core

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

type Container struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Image  string `json:"image"`
	State  string `json:"state"`
	Status string `json:"status"`
}

type ContainersInfo struct {
	Runtime    string      `json:"runtime,omitempty"`
	Running    int         `json:"running"`
	Containers []Container `json:"containers"`
}

func ContainersRead() ContainersInfo {
	info := ContainersInfo{
		Containers: make([]Container, 0),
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

	cmd := exec.CommandContext(ctx, runtimeBin, "ps", "--format", "{{.ID}}|{{.Names}}|{{.Image}}|{{.State}}|{{.Status}}")
	out, err := cmd.Output()
	if err != nil {
		return info
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 5 {
			continue
		}
		info.Containers = append(info.Containers, Container{
			ID:     parts[0],
			Name:   parts[1],
			Image:  parts[2],
			State:  parts[3],
			Status: parts[4],
		})
	}

	info.Running = len(info.Containers)
	return info
}
