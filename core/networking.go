package core

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

type NetworkInterface struct {
	Name      string   `json:"name"`
	Up        bool     `json:"up"`
	IPs       []string `json:"ips"`
	RxMB      float64  `json:"rx_mb"`
	TxMB      float64  `json:"tx_mb"`
	RxPackets uint64   `json:"rx_packets"`
	TxPackets uint64   `json:"tx_packets"`
}

type netIO struct {
	rxBytes   uint64
	rxPackets uint64
	txBytes   uint64
	txPackets uint64
}

func readNetDev() (map[string]netIO, error) {
	crudo, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return nil, fmt.Errorf("Error reading /proc/net/dev: %w", err)
	}

	stats := make(map[string]netIO)
	lines := strings.Split(string(crudo), "\n")
	for _, line := range lines {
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

		stats[name] = netIO{
			rxBytes:   rxBytes,
			rxPackets: rxPackets,
			txBytes:   txBytes,
			txPackets: txPackets,
		}
	}

	return stats, nil
}

func isVirtualInterface(name string) bool {
	for _, prefix := range []string{"veth", "br-", "docker"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func NetworkingRead() ([]NetworkInterface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("Error listing interfaces: %w", err)
	}

	ioStats, err := readNetDev()
	if err != nil {
		return nil, err
	}

	result := make([]NetworkInterface, 0, len(ifaces))
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 || isVirtualInterface(iface.Name) {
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
		result = append(result, NetworkInterface{
			Name:      iface.Name,
			Up:        iface.Flags&net.FlagUp != 0,
			IPs:       ips,
			RxMB:      BytesToMB(io.rxBytes),
			TxMB:      BytesToMB(io.txBytes),
			RxPackets: io.rxPackets,
			TxPackets: io.txPackets,
		})
	}

	return result, nil
}
