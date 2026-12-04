package scanner

import (
	"context"
	"fmt"
	"sort"

	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

const NotAvailable = "N/A"

const bytesPerMB = 1024 * 1024

type Entry struct {
	Port        int
	Protocol    string
	PID         int
	Name        string
	MemoryMB    float64
	MemoryKnown bool
	Command     string
	Cwd         string
}

type listener struct {
	port     int
	protocol string
	pid      int32
}

type listenerKey struct {
	port     int
	protocol string
}

type processInfo struct {
	name        string
	memoryMB    float64
	memoryKnown bool
	command     string
	cwd         string
}

func Scan(ctx context.Context) ([]Entry, error) {
	tcp, err := net.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return nil, fmt.Errorf("read tcp connections: %w", err)
	}
	udp, err := net.ConnectionsWithContext(ctx, "udp")
	if err != nil {
		return nil, fmt.Errorf("read udp connections: %w", err)
	}

	listeners := collectListeners(tcp, udp)
	cache := make(map[int32]processInfo)
	entries := make([]Entry, 0, len(listeners))

	for _, l := range listeners {
		info, ok := cache[l.pid]
		if !ok {
			info = readProcess(ctx, l.pid)
			cache[l.pid] = info
		}
		entries = append(entries, Entry{
			Port:        l.port,
			Protocol:    l.protocol,
			PID:         int(l.pid),
			Name:        info.name,
			MemoryMB:    info.memoryMB,
			MemoryKnown: info.memoryKnown,
			Command:     info.command,
			Cwd:         info.cwd,
		})
	}

	return entries, nil
}

func collectListeners(tcp, udp []net.ConnectionStat) []listener {
	unique := make(map[listenerKey]listener)

	add := func(protocol string, c net.ConnectionStat) {
		key := listenerKey{port: int(c.Laddr.Port), protocol: protocol}
		existing, found := unique[key]
		if found && (existing.pid != 0 || c.Pid == 0) {
			return
		}
		unique[key] = listener{port: key.port, protocol: protocol, pid: c.Pid}
	}

	for _, c := range tcp {
		if c.Status == "LISTEN" && c.Laddr.Port != 0 {
			add("tcp", c)
		}
	}
	for _, c := range udp {
		if c.Laddr.Port != 0 && c.Raddr.Port == 0 {
			add("udp", c)
		}
	}

	result := make([]listener, 0, len(unique))
	for _, l := range unique {
		result = append(result, l)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].port != result[j].port {
			return result[i].port < result[j].port
		}
		return result[i].protocol < result[j].protocol
	})
	return result
}

func readProcess(ctx context.Context, pid int32) processInfo {
	unknown := processInfo{name: NotAvailable, command: NotAvailable, cwd: NotAvailable}
	if pid <= 0 {
		return unknown
	}

	p, err := process.NewProcessWithContext(ctx, pid)
	if err != nil {
		return unknown
	}

	name, err := p.NameWithContext(ctx)
	command, cmdErr := p.CmdlineWithContext(ctx)
	cwd, cwdErr := p.CwdWithContext(ctx)
	info := processInfo{
		name:    valueOrNA(name, err),
		command: valueOrNA(command, cmdErr),
		cwd:     valueOrNA(cwd, cwdErr),
	}

	mem, err := p.MemoryInfoWithContext(ctx)
	if err == nil && mem != nil {
		info.memoryMB = bytesToMB(mem.RSS)
		info.memoryKnown = true
	}

	return info
}

func bytesToMB(b uint64) float64 {
	return float64(b) / bytesPerMB
}

func valueOrNA(value string, err error) string {
	if err != nil || value == "" {
		return NotAvailable
	}
	return value
}
