package collector

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type DirUsage struct {
	Path   string  `json:"path"`
	Bytes  uint64  `json:"bytes"`
	SizeMB float64 `json:"size_mb"`
	SizeGB float64 `json:"size_gb"`
}

type StorageTopData struct {
	Path      string     `json:"path"`
	Dirs      []DirUsage `json:"dirs"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func parseDuOutput(output string, rootPath string, limit int) []DirUsage {
	if limit <= 0 {
		limit = 10
	}
	cleanRoot := filepath.Clean(rootPath)
	dirs := make([]DirUsage, 0)

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.SplitN(line, "\t", 2)
		if len(fields) != 2 {
			continue
		}
		sizeBytes, err := strconv.ParseUint(strings.TrimSpace(fields[0]), 10, 64)
		if err != nil {
			continue
		}
		p := filepath.Clean(strings.TrimSpace(fields[1]))
		if p == cleanRoot {
			continue
		}

		dirs = append(dirs, DirUsage{
			Path:   p,
			Bytes:  sizeBytes,
			SizeMB: BytesToMB(sizeBytes),
			SizeGB: BytesToGB(sizeBytes),
		})
	}

	sort.Slice(dirs, func(i, j int) bool {
		return dirs[i].Bytes > dirs[j].Bytes
	})
	if len(dirs) > limit {
		dirs = dirs[:limit]
	}
	return dirs
}

func ReadTopDirs(targetPath string, limit int) (StorageTopData, error) {
	if targetPath == "" {
		targetPath = "/"
	}
	cleanPath := filepath.Clean(targetPath)
	if !filepath.IsAbs(cleanPath) {
		return StorageTopData{}, fmt.Errorf("path must be absolute")
	}
	info, err := os.Stat(cleanPath)
	if err != nil || !info.IsDir() {
		return StorageTopData{}, fmt.Errorf("directory not accessible: %s", cleanPath)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// -x stays on the same filesystem to avoid scanning virtual mounts (/proc, /sys, etc.)
	out, _ := exec.CommandContext(ctx, "du", "-x", "-B1", "--max-depth=1", cleanPath).Output()
	dirs := parseDuOutput(string(out), cleanPath, limit)

	return StorageTopData{
		Path:      cleanPath,
		Dirs:      dirs,
		UpdatedAt: time.Now(),
	}, nil
}
