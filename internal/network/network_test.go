package network

import (
	"testing"

	"github.com/selimstone/procmosaic/internal/model"
	gnet "github.com/shirou/gopsutil/v4/net"
)

func TestConvertConnectionSupportsIPv4AndIPv6TCPUDP(t *testing.T) {
	tests := []struct {
		name       string
		family     uint32
		socketType uint32
		want       string
	}{
		{name: "IPv4 TCP", family: 2, socketType: 1, want: "tcp"},
		{name: "Linux IPv6 UDP", family: 10, socketType: 2, want: "udp"},
		{name: "Windows IPv6 TCP", family: 23, socketType: 1, want: "tcp"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := convertConnection(gnet.ConnectionStat{
				Family: test.family,
				Type:   test.socketType,
				Laddr:  gnet.Addr{IP: "127.0.0.1", Port: 8080},
				Raddr:  gnet.Addr{IP: "192.0.2.1", Port: 443},
				Pid:    42,
			}, "test-process")
			if !ok {
				t.Fatal("expected supported IP connection")
			}
			if got.Protocol != test.want || got.PID != 42 || got.ProcessName != "test-process" {
				t.Fatalf("unexpected converted connection: %#v", got)
			}
		})
	}
}

func TestConvertConnectionRejectsUnixAndUnknownSockets(t *testing.T) {
	tests := []gnet.ConnectionStat{
		{Family: 1, Type: 1}, // AF_UNIX stream socket
		{Family: 2, Type: 3}, // unsupported IP socket type
		{Family: 99, Type: 1},
	}
	for _, input := range tests {
		if _, ok := convertConnection(input, ""); ok {
			t.Fatalf("unexpectedly accepted unsupported connection: %#v", input)
		}
	}
}

func TestFilterByPID(t *testing.T) {
	items := []model.Connection{
		{PID: 1, Protocol: "tcp"},
		{PID: 2, Protocol: "udp"},
		{PID: 1, Protocol: "udp"},
	}
	got := FilterByPID(items, 1)
	if len(got) != 2 {
		t.Fatalf("got %d connections, want 2", len(got))
	}
	for _, item := range got {
		if item.PID != 1 {
			t.Fatalf("unexpected PID in filtered results: %#v", item)
		}
	}
}
