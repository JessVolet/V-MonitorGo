package core

import (
	"context"
	"sync"
	"time"
	"v-monitor/config"
)

type StaticData struct {
	Hostname  string    `json:"hostname"`
	OS        string    `json:"os"`
	Kernel    string    `json:"kernel"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DynamicData struct {
	Uptime     [2]int             `json:"uptime"`
	CPU        CPU                `json:"cpu"`
	Memory     Memory             `json:"memory"`
	Disks      []Disk             `json:"disks"`
	Network    []NetworkInterface `json:"network"`
	Containers ContainersInfo     `json:"containers"`
	Alerts     Alerts             `json:"alerts"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

type MasterData struct {
	Static  StaticData  `json:"static"`
	Dynamic DynamicData `json:"dynamic"`
}

type Monitor struct {
	cfg  config.Config
	mu   sync.RWMutex
	data MasterData
}

func NewMonitor(cfg config.Config) *Monitor {
	return &Monitor{cfg: cfg}
}

func (m *Monitor) CollectStatic() {
	info, err := ReadSysInfo()
	if err != nil {
		return
	}

	m.mu.Lock()
	m.data.Static = StaticData{
		Hostname:  info.Hostname,
		OS:        info.OS,
		Kernel:    info.Kernel,
		UpdatedAt: time.Now(),
	}
	m.mu.Unlock()
}

func (m *Monitor) CollectDynamic() {
	var (
		wg         sync.WaitGroup
		uptime     [2]int
		cpu        CPU
		mem        Memory
		disks      []Disk
		network    []NetworkInterface
		containers ContainersInfo
	)

	wg.Add(6)

	go func() {
		defer wg.Done()
		if v, err := Uptime(); err == nil {
			uptime = v
		}
	}()

	go func() {
		defer wg.Done()
		if v, err := CpuRead(); err == nil {
			cpu = v
		}
	}()

	go func() {
		defer wg.Done()
		if v, err := MemoryRead("GB"); err == nil {
			mem = v
		}
	}()

	go func() {
		defer wg.Done()
		if v, err := DiskRead(); err == nil {
			disks = v
		}
	}()

	go func() {
		defer wg.Done()
		if v, err := NetworkingRead(); err == nil {
			network = v
		}
	}()

	go func() {
		defer wg.Done()
		containers = ContainersRead()
	}()

	wg.Wait()

	alerts := EvaluateAlerts(m.cfg.Umbrals, cpu, mem, disks)

	m.mu.Lock()
	m.data.Dynamic = DynamicData{
		Uptime:     uptime,
		CPU:        cpu,
		Memory:     mem,
		Disks:      disks,
		Network:    network,
		Containers: containers,
		Alerts:     alerts,
		UpdatedAt:  time.Now(),
	}
	m.mu.Unlock()
}

func (m *Monitor) Start(ctx context.Context) {
	m.CollectStatic()
	m.CollectDynamic()

	dynamicTicker := time.NewTicker(time.Duration(m.cfg.IntervalS) * time.Second)
	staticTicker := time.NewTicker(time.Duration(m.cfg.StaticIntervalS) * time.Second)

	go func() {
		defer dynamicTicker.Stop()
		defer staticTicker.Stop()

		for {
			select {
			case <-dynamicTicker.C:
				m.CollectDynamic()
			case <-staticTicker.C:
				m.CollectStatic()
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (m *Monitor) Snapshot() MasterData {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data
}

func (m *Monitor) DynamicSnapshot() DynamicData {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data.Dynamic
}

func (m *Monitor) StaticSnapshot() StaticData {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data.Static
}
