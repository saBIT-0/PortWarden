package ui

import (
	"testing"

	"github.com/saBIT-0/PortWarden/internal/scanner"
)

func TestFormatMemory(t *testing.T) {
	cases := []struct {
		name  string
		entry scanner.Entry
		want  string
	}{
		{"one decimal", scanner.Entry{MemoryMB: 142.7, MemoryKnown: true}, "142.7"},
		{"rounds down", scanner.Entry{MemoryMB: 12.34, MemoryKnown: true}, "12.3"},
		{"rounds up", scanner.Entry{MemoryMB: 12.36, MemoryKnown: true}, "12.4"},
		{"zero but known", scanner.Entry{MemoryMB: 0, MemoryKnown: true}, "0.0"},
		{"unknown", scanner.Entry{MemoryMB: 99, MemoryKnown: false}, scanner.NotAvailable},
	}
	for _, c := range cases {
		if got := formatMemory(c.entry); got != c.want {
			t.Errorf("%s: formatMemory = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestFilterEntries(t *testing.T) {
	entries := []scanner.Entry{
		entryNamed(3000, 1, "node", "node server.js"),
		entryNamed(5432, 2, "postgres", "/usr/bin/postgres -D /data"),
		entryNamed(6379, 3, "redis-server", "redis-server *:6379"),
	}

	cases := []struct {
		query string
		want  []int
	}{
		{"", []int{3000, 5432, 6379}},
		{"   ", []int{3000, 5432, 6379}},
		{"3000", []int{3000}},
		{"63", []int{6379}},
		{"POSTGRES", []int{5432}},
		{"server", []int{3000, 6379}},
		{"/data", []int{5432}},
		{"nothing", nil},
	}
	for _, c := range cases {
		got := filterEntries(entries, c.query)
		if len(got) != len(c.want) {
			t.Errorf("query %q: expected %d rows, got %d", c.query, len(c.want), len(got))
			continue
		}
		for i, port := range c.want {
			if got[i].Port != port {
				t.Errorf("query %q: row %d expected port %d, got %d", c.query, i, port, got[i].Port)
			}
		}
	}
}

func TestFilterKeepsOriginalOrder(t *testing.T) {
	entries := []scanner.Entry{
		entryNamed(80, 1, "nginx", "nginx"),
		entryNamed(8080, 2, "go", "go run ."),
		entryNamed(9000, 3, "php", "php-fpm"),
	}
	got := filterEntries(entries, "80")
	if len(got) != 2 || got[0].Port != 80 || got[1].Port != 8080 {
		t.Errorf("unexpected result: %+v", got)
	}
}
