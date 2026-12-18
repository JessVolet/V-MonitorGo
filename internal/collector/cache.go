package collector

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"
	"v-monitor/config"
)

const Version = "1.0.0"

type OverviewData struct {
	Uptime      [2]int     `json:"uptime"`
	CPU         CPUInfo    `json:"cpu"`
	Memory      MemoryInfo `json:"memory"`
	RootDisk    *DiskInfo  `json:"root_disk"`
	AlertsCount int        `json:"alerts_count"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type StorageData struct {
	Disks     []DiskInfo `json:"disks"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type NetworkData struct {
	Interfaces []NetworkInterface `json:"interfaces"`
	UpdatedAt  time.Time          `json:"updated_at"`
}

type ContainersData struct {
	ContainersInfo
	UpdatedAt time.Time `json:"updated_at"`
}

type HealthData struct {
	Status    string    `json:"status"`
	Version   string    `json:"version"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FullSnapshot struct {
	Static     StaticInfo     `json:"static"`
	Overview   OverviewData   `json:"overview"`
	Storage    StorageData    `json:"storage"`
	Network    NetworkData    `json:"network"`
	Containers ContainersData `json:"containers"`
	Alerts     AlertsInfo     `json:"alerts"`
}

type Cache struct {
	cfg        config.Config
	netCol     *NetworkCollector
	mu         sync.RWMutex
	static     StaticInfo
	uptime     [2]int
	cpu        CPUInfo
	memory     MemoryInfo
	disks      []DiskInfo
	storageAt  time.Time
	network    []NetworkInterface
	networkAt  time.Time
	containers ContainersData
	alerts     AlertsInfo
	overviewAt time.Time
}

func NewCache(cfg config.Config) *Cache {
	return &Cache{
		cfg:    cfg,
		netCol: NewNetworkCollector(),
		disks:  make([]DiskInfo, 0),
		network: make([]NetworkInterface, 0),
		alerts: AlertsInfo{Items: make([]AlertItem, 0)},
		containers: ContainersData{
			ContainersInfo: ContainersInfo{Containers: make([]ContainerInfo, 0)},
		},
	}
}

func (c *Cache) CollectStatic() {
	info, err := ReadStatic()
	if err != nil {
		log.Printf("[ERROR] static collector: %v", err)
		return
	}
	c.mu.Lock()
	c.static = info
	c.mu.Unlock()
}

func (c *Cache) CollectStorage() {
	disks, err := ReadStorage()
	if err != nil {
		log.Printf("[ERROR] storage collector: %v", err)
		return
	}

	c.mu.Lock()
	c.disks = disks
	c.storageAt = time.Now()
	c.alerts = EvaluateAlerts(c.cfg.Umbrals, c.cpu, c.memory, c.disks)
	c.mu.Unlock()
}

func (c *Cache) CollectContainers() {
	info := ReadContainers()

	c.mu.Lock()
	c.containers = ContainersData{
		ContainersInfo: info,
		UpdatedAt:      time.Now(),
	}
	c.mu.Unlock()
}

func (c *Cache) CollectFast() {
	var (
		wg      sync.WaitGroup
		uptime  [2]int
		cpu     CPUInfo
		mem     MemoryInfo
		network []NetworkInterface
	)

	wg.Add(4)

	go func() {
		defer wg.Done()
		v, err := ReadUptime()
		if err != nil {
			log.Printf("[ERROR] uptime collector: %v", err)
			return
		}
		uptime = v
	}()

	go func() {
		defer wg.Done()
		v, err := ReadCPU()
		if err != nil {
			log.Printf("[ERROR] cpu collector: %v", err)
			return
		}
		cpu = v
	}()

	go func() {
		defer wg.Done()
		v, err := ReadMemory()
		if err != nil {
			log.Printf("[ERROR] memory collector: %v", err)
			return
		}
		mem = v
	}()

	go func() {
		defer wg.Done()
		v, err := c.netCol.Read()
		if err != nil {
			log.Printf("[ERROR] network collector: %v", err)
			return
		}
		network = v
	}()

	wg.Wait()

	now := time.Now()
	c.mu.Lock()
	c.uptime = uptime
	c.cpu = cpu
	c.memory = mem
	if network != nil {
		c.network = network
		c.networkAt = now
	}
	c.alerts = EvaluateAlerts(c.cfg.Umbrals, c.cpu, c.memory, c.disks)
	c.overviewAt = now
	c.mu.Unlock()
}

func (c *Cache) Start(ctx context.Context) {
	var initWg sync.WaitGroup
	initWg.Add(4)
	go func() { defer initWg.Done(); c.CollectStatic() }()
	go func() { defer initWg.Done(); c.CollectStorage() }()
	go func() { defer initWg.Done(); c.CollectContainers() }()
	go func() { defer initWg.Done(); c.CollectFast() }()
	initWg.Wait()

	fastTicker := time.NewTicker(time.Duration(c.cfg.IntervalS) * time.Second)
	containersTicker := time.NewTicker(time.Duration(c.cfg.ContainersIntervalS) * time.Second)
	storageTicker := time.NewTicker(time.Duration(c.cfg.StorageIntervalS) * time.Second)
	staticTicker := time.NewTicker(time.Duration(c.cfg.StaticIntervalS) * time.Second)

	go func() {
		defer fastTicker.Stop()
		defer containersTicker.Stop()
		defer storageTicker.Stop()
		defer staticTicker.Stop()

		for {
			select {
			case <-fastTicker.C:
				c.CollectFast()
			case <-containersTicker.C:
				c.CollectContainers()
			case <-storageTicker.C:
				c.CollectStorage()
			case <-staticTicker.C:
				c.CollectStatic()
			case <-ctx.Done():
				return
			}
		}
	}()
}

func (c *Cache) Static() StaticInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.static
}

func (c *Cache) Overview() OverviewData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return OverviewData{
		Uptime:      c.uptime,
		CPU:         c.cpu,
		Memory:      c.memory,
		RootDisk:    RootDisk(c.disks),
		AlertsCount: c.alerts.ActiveCount,
		UpdatedAt:   c.overviewAt,
	}
}

func (c *Cache) Storage() StorageData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return StorageData{
		Disks:     c.disks,
		UpdatedAt: c.storageAt,
	}
}

func (c *Cache) Network(includeAll bool) NetworkData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return NetworkData{
		Interfaces: FilterNetwork(c.network, includeAll),
		UpdatedAt:  c.networkAt,
	}
}

func (c *Cache) Containers() ContainersData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.containers
}

func (c *Cache) Container(idOrName string, includeSize bool) (ContainerInfo, bool) {
	c.mu.RLock()
	var found ContainerInfo
	ok := false
	for _, item := range c.containers.Containers {
		if item.ID == idOrName || item.Name == idOrName || (len(idOrName) >= 4 && strings.HasPrefix(item.ID, idOrName)) {
			found = item
			ok = true
			break
		}
	}
	c.mu.RUnlock()

	if !ok {
		return ContainerInfo{}, false
	}

	if includeSize {
		if rw, virt, sizeOK := ReadContainerSize(found.runtimeBin, found.socketURL, found.ID); sizeOK {
			found.DiskRWBytes = &rw
			found.DiskVirtualBytes = &virt
		}
	}

	return found, true
}

func (c *Cache) Alerts() AlertsInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.alerts
}

func (c *Cache) Health() HealthData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return HealthData{
		Status:    "ok",
		Version:   Version,
		UpdatedAt: c.overviewAt,
	}
}

func (c *Cache) All() FullSnapshot {
	return FullSnapshot{
		Static:     c.Static(),
		Overview:   c.Overview(),
		Storage:    c.Storage(),
		Network:    c.Network(false),
		Containers: c.Containers(),
		Alerts:     c.Alerts(),
	}
}
