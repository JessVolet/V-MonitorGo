package collector

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type NetworkInterface struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Up        bool     `json:"up"`
	IPs       []string `json:"ips"`
	Gateway   string   `json:"gateway,omitempty"`
	RxMB      float64  `json:"rx_mb"`
	TxMB      float64  `json:"tx_mb"`
	RxBps     float64  `json:"rx_bps"`
	TxBps     float64  `json:"tx_bps"`
	RxPackets uint64   `json:"rx_packets"`
	TxPackets uint64   `json:"tx_packets"`
}

type netDevStats struct {
	rxBytes   uint64
	rxPackets uint64
	txBytes   uint64
	txPackets uint64
}

type netSample struct {
	rxBytes uint64
	txBytes uint64
	at      time.Time
}

type NetworkCollector struct {
	mu   sync.Mutex
	prev map[string]netSample
}

func NewNetworkCollector() *NetworkCollector {
	return &NetworkCollector{
		prev: make(map[string]netSample),
	}
}

func interfaceType(name string) string {
	for _, prefix := range []string{"veth", "br-", "docker", "virbr", "tun", "tap", "lo"} {
		if strings.HasPrefix(name, prefix) {
			return "virtual"
		}
	}
	return "physical"
}

func parseHexIPv4(hexStr string) string {
	if len(hexStr) != 8 {
		return ""
	}
	val, err := strconv.ParseUint(hexStr, 16, 32)
	if err != nil || val == 0 {
		return ""
	}
	return fmt.Sprintf("%d.%d.%d.%d",
		byte(val&0xff),
		byte((val>>8)&0xff),
		byte((val>>16)&0xff),
		byte((val>>24)&0xff),
	)
}

func readGateways() map[string]string {
	gateways := make(map[string]string)
	crudo, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return gateways
	}

	for _, line := range strings.Split(string(crudo), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] == "Iface" {
			continue
		}
		if fields[1] == "00000000" && fields[2] != "00000000" {
			if gw := parseHexIPv4(fields[2]); gw != "" {
				gateways[fields[0]] = gw
			}
		}
	}
	return gateways
}

func readNetDev() (map[string]netDevStats, error) {
	crudo, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return nil, fmt.Errorf("error reading /proc/net/dev: %w", err)
	}

	stats := make(map[string]netDevStats)
	for _, line := range strings.Split(string(crudo), "\n") {
		colonIdx := strings.Index(line, ":")
		if colonIdx == -1 {
			continue
		}

		name := strings.TrimSpace(line[:colonIdx])
		fields := strings.Fields(line[colonIdx+1:])
		if len(fields) < 10 {
			continue
		}

		rxBytes, _ := strconv.ParseUint(fields[0], 10, 64)
		rxPackets, _ := strconv.ParseUint(fields[1], 10, 64)
		txBytes, _ := strconv.ParseUint(fields[8], 10, 64)
		txPackets, _ := strconv.ParseUint(fields[9], 10, 64)

		stats[name] = netDevStats{
			rxBytes:   rxBytes,
			rxPackets: rxPackets,
			txBytes:   txBytes,
			txPackets: txPackets,
		}
	}
	return stats, nil
}

func (nc *NetworkCollector) Read() ([]NetworkInterface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("error listing interfaces: %w", err)
	}

	ioStats, err := readNetDev()
	if err != nil {
		return nil, err
	}

	gateways := readGateways()
	now := time.Now()

	nc.mu.Lock()
	defer nc.mu.Unlock()

	result := make([]NetworkInterface, 0, len(ifaces))
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		ips := make([]string, 0)
		if err == nil {
			for _, addr := range addrs {
				ips = append(ips, addr.String())
			}
		}

		io := ioStats[iface.Name]
		var rxBps, txBps float64
		if prev, ok := nc.prev[iface.Name]; ok {
			elapsed := now.Sub(prev.at).Seconds()
			if elapsed > 0 && io.rxBytes >= prev.rxBytes && io.txBytes >= prev.txBytes {
				rxBps = Round2(float64(io.rxBytes-prev.rxBytes) / elapsed)
				txBps = Round2(float64(io.txBytes-prev.txBytes) / elapsed)
			}
		}
		nc.prev[iface.Name] = netSample{
			rxBytes: io.rxBytes,
			txBytes: io.txBytes,
			at:      now,
		}

		result = append(result, NetworkInterface{
			Name:      iface.Name,
			Type:      interfaceType(iface.Name),
			Up:        iface.Flags&net.FlagUp != 0,
			IPs:       ips,
			Gateway:   gateways[iface.Name],
			RxMB:      BytesToMB(io.rxBytes),
			TxMB:      BytesToMB(io.txBytes),
			RxBps:     rxBps,
			TxBps:     txBps,
			RxPackets: io.rxPackets,
			TxPackets: io.txPackets,
		})
	}

	return result, nil
}

func FilterNetwork(ifaces []NetworkInterface, includeAll bool) []NetworkInterface {
	if includeAll {
		return ifaces
	}
	filtered := make([]NetworkInterface, 0, len(ifaces))
	for _, iface := range ifaces {
		if iface.Type == "physical" {
			filtered = append(filtered, iface)
		}
	}
	return filtered
}
