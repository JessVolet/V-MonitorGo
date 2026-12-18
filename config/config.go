package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Umbrals struct {
	CPUMax float64 `json:"cpu_max"`
	RAMMax float64 `json:"ram_max"`
	DiskMax float64 `json:"disk_max"`
}

type Config struct {
	IntervalS           int     `json:"interval_s"`
	ContainersIntervalS int     `json:"containers_interval_s"`
	StorageIntervalS    int     `json:"storage_interval_s"`
	StaticIntervalS     int     `json:"static_interval_s"`
	HTTPPort            string  `json:"http_port"`
	BinRute             string  `json:"bin_rute"`
	ServiceRute         string  `json:"service_rute"`
	Umbrals             Umbrals `json:"umbrals"`
}

func Charge(rute string) (Config, error) {
	var cfg Config

	data, err := os.ReadFile(rute)
	if err != nil {
		return cfg, fmt.Errorf("Can't read %s: %w", rute, err)
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("invalid JSON on %s: %w", rute, err)
	}

	if cfg.IntervalS <= 0 {
		cfg.IntervalS = 5
	}
	if cfg.ContainersIntervalS <= 0 {
		cfg.ContainersIntervalS = 5
	}
	if cfg.StorageIntervalS <= 0 {
		cfg.StorageIntervalS = 30
	}
	if cfg.StaticIntervalS <= 0 {
		cfg.StaticIntervalS = 7200
	}
	if cfg.HTTPPort == "" {
		cfg.HTTPPort = ":61208"
	}

	return cfg, nil
}