package scanner

import (
	"context"
	"errors"
	"testing"

	"github.com/shirou/gopsutil/v4/net"
)

func conn(port uint32, status string, pid int32) net.ConnectionStat {
	return net.ConnectionStat{
		Laddr:  net.Addr{IP: "0.0.0.0", Port: port},
		Status: status,
		Pid:    pid,
	}
}

func TestCollectListenersFiltersAndSorts(t *testing.T) {
	tcp := []net.ConnectionStat{
		conn(8080, "LISTEN", 10),
		conn(22, "LISTEN", 1),
		conn(443, "ESTABLISHED", 5),
		conn(3000, "LISTEN", 7),
	}
	udp := []net.ConnectionStat{
		conn(53, "NONE", 2),
		{Laddr: net.Addr{Port: 5353}, Raddr: net.Addr{IP: "1.1.1.1", Port: 53}, Pid: 3},
	}

	got := collectListeners(tcp, udp)

	want := []listener{
		{port: 22, protocol: "tcp", pid: 1},
		{port: 53, protocol: "udp", pid: 2},
		{port: 3000, protocol: "tcp", pid: 7},
		{port: 8080, protocol: "tcp", pid: 10},
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d listeners, got %d: %+v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("listener %d: expected %+v, got %+v", i, want[i], got[i])
		}
	}
}

func TestCollectListenersSortsNumerically(t *testing.T) {
	tcp := []net.ConnectionStat{
		conn(100, "LISTEN", 1),
		conn(9, "LISTEN", 2),
		conn(65535, "LISTEN", 3),
		conn(80, "LISTEN", 4),
	}

	got := collectListeners(tcp, nil)

	wantPorts := []int{9, 80, 100, 65535}
	if len(got) != len(wantPorts) {
		t.Fatalf("expected %d listeners, got %d", len(wantPorts), len(got))
	}
	for i, port := range wantPorts {
		if got[i].port != port {
			t.Errorf("position %d: expected port %d, got %d", i, port, got[i].port)
		}
	}
}

func TestCollectListenersSortsByProtocolWithinPort(t *testing.T) {
	got := collectListeners(
		[]net.ConnectionStat{conn(53, "LISTEN", 1)},
		[]net.ConnectionStat{conn(53, "NONE", 2)},
	)
	if len(got) != 2 {
		t.Fatalf("expected 2 listeners, got %d", len(got))
	}
	if got[0].protocol != "tcp" || got[1].protocol != "udp" {
		t.Errorf("unexpected order: %+v", got)
	}
}

func TestCollectListenersDeduplicates(t *testing.T) {
	tcp := []net.ConnectionStat{
		conn(80, "LISTEN", 0),
		conn(80, "LISTEN", 42),
		conn(80, "LISTEN", 43),
	}

	got := collectListeners(tcp, nil)

	if len(got) != 1 {
		t.Fatalf("expected 1 listener, got %d: %+v", len(got), got)
	}
	if got[0].pid != 42 {
		t.Errorf("expected pid 42, got %d", got[0].pid)
	}
}

func TestCollectListenersMergesIPv4AndIPv6(t *testing.T) {
	v4 := conn(8080, "LISTEN", 10)
	v6 := conn(8080, "LISTEN", 10)
	v6.Laddr.IP = "::"

	got := collectListeners([]net.ConnectionStat{v4, v6}, nil)

	if len(got) != 1 {
		t.Fatalf("expected IPv4 and IPv6 listeners merged into 1, got %d", len(got))
	}
}

func TestCollectListenersIgnoresUnboundPorts(t *testing.T) {
	got := collectListeners(
		[]net.ConnectionStat{conn(0, "LISTEN", 1)},
		[]net.ConnectionStat{conn(0, "NONE", 2)},
	)
	if len(got) != 0 {
		t.Errorf("expected no listeners for port 0, got %+v", got)
	}
}

func TestBytesToMB(t *testing.T) {
	cases := []struct {
		bytes uint64
		want  float64
	}{
		{0, 0},
		{1024 * 1024, 1},
		{1536 * 1024, 1.5},
		{512 * 1024 * 1024, 512},
	}
	for _, c := range cases {
		if got := bytesToMB(c.bytes); got != c.want {
			t.Errorf("bytesToMB(%d) = %v, want %v", c.bytes, got, c.want)
		}
	}
}

func TestValueOrNA(t *testing.T) {
	if got := valueOrNA("x", nil); got != "x" {
		t.Errorf("expected x, got %q", got)
	}
	if got := valueOrNA("x", errors.New("denied")); got != NotAvailable {
		t.Errorf("expected N/A on error, got %q", got)
	}
	if got := valueOrNA("", nil); got != NotAvailable {
		t.Errorf("expected N/A on empty value, got %q", got)
	}
}

func TestReadProcessInvalidPID(t *testing.T) {
	info := readProcess(context.Background(), 0)
	if info.name != NotAvailable || info.command != NotAvailable || info.cwd != NotAvailable || info.memoryKnown {
		t.Errorf("expected unknown process info, got %+v", info)
	}
}

func TestScanReturnsSortedEntries(t *testing.T) {
	entries, err := Scan(context.Background())
	if err != nil {
		t.Skipf("cannot read connections in this environment: %v", err)
	}

	for i, e := range entries {
		if e.Port <= 0 || e.Port > 65535 {
			t.Errorf("entry %d has invalid port %d", i, e.Port)
		}
		if e.Protocol != "tcp" && e.Protocol != "udp" {
			t.Errorf("entry %d has unexpected protocol %q", i, e.Protocol)
		}
		if i > 0 && entries[i-1].Port > e.Port {
			t.Errorf("entries not sorted: port %d before %d", entries[i-1].Port, e.Port)
		}
	}
}
