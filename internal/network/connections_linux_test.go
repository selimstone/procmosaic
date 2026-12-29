//go:build linux

package network

import (
	"encoding/binary"
	"net"
	"os"
	"testing"

	gnet "github.com/shirou/gopsutil/v4/net"
	"golang.org/x/sys/unix"
)

func TestParseDiagDatagramIPv4TCP(t *testing.T) {
	payload := make([]byte, 72)
	payload[0] = unix.AF_INET
	payload[1] = 1
	binary.BigEndian.PutUint16(payload[4:6], 8080)
	binary.BigEndian.PutUint16(payload[6:8], 443)
	copy(payload[8:12], net.ParseIP("127.0.0.1").To4())
	copy(payload[24:28], net.ParseIP("192.0.2.1").To4())

	input := appendNetlinkMessage(nil, unix.SOCK_DIAG_BY_FAMILY, payload)
	input = appendNetlinkMessage(input, unix.NLMSG_DONE, nil)
	items, done, err := parseDiagDatagram(input, unix.AF_INET, unix.IPPROTO_TCP)
	if err != nil || !done {
		t.Fatalf("parseDiagDatagram() = %v, %v, %v", items, done, err)
	}
	if len(items) != 1 {
		t.Fatalf("parsed %d items, want 1", len(items))
	}
	item := items[0]
	if item.Family != unix.AF_INET || item.Type != 1 ||
		item.Laddr.IP != "127.0.0.1" || item.Laddr.Port != 8080 ||
		item.Raddr.IP != "192.0.2.1" || item.Raddr.Port != 443 ||
		item.Status != "ESTABLISHED" {
		t.Fatalf("unexpected diagnostic record: %+v", item)
	}
}

func TestParseDiagDatagramIPv6UDP(t *testing.T) {
	payload := make([]byte, 72)
	payload[0] = unix.AF_INET6
	binary.BigEndian.PutUint16(payload[4:6], 5353)
	copy(payload[8:24], net.ParseIP("::1").To16())
	copy(payload[24:40], net.ParseIP("2001:db8::1").To16())

	input := appendNetlinkMessage(nil, unix.SOCK_DIAG_BY_FAMILY, payload)
	items, done, err := parseDiagDatagram(input, unix.AF_INET6, unix.IPPROTO_UDP)
	if err != nil || done {
		t.Fatalf("parseDiagDatagram() = %v, %v, %v", items, done, err)
	}
	if len(items) != 1 {
		t.Fatalf("parsed %d items, want 1", len(items))
	}
	item := items[0]
	if item.Family != unix.AF_INET6 || item.Type != 2 ||
		item.Laddr.IP != "::1" || item.Laddr.Port != 5353 ||
		item.Raddr.IP != "2001:db8::1" || item.Status != "" {
		t.Fatalf("unexpected diagnostic record: %+v", item)
	}
}

func TestParseDiagDatagramRejectsInvalidLength(t *testing.T) {
	input := make([]byte, 16)
	binary.NativeEndian.PutUint32(input[:4], 15)
	if _, _, err := parseDiagDatagram(input, unix.AF_INET, unix.IPPROTO_TCP); err == nil {
		t.Fatal("expected invalid netlink message length error")
	}
}

func TestMergeSocketConnectionsJoinsProcessOwnership(t *testing.T) {
	diag := []gnet.ConnectionStat{{
		Family: unix.AF_INET,
		Type:   1,
		Laddr:  gnet.Addr{IP: "127.0.0.1", Port: 80},
		Raddr:  gnet.Addr{IP: "192.0.2.1", Port: 50000},
	}}
	proc := []gnet.ConnectionStat{
		{Family: unix.AF_INET, Type: 1, Laddr: diag[0].Laddr, Raddr: diag[0].Raddr, Pid: 42},
		{Family: unix.AF_INET, Type: 1, Laddr: diag[0].Laddr, Raddr: diag[0].Raddr, Pid: 42},
	}

	got := mergeSocketConnections(diag, proc)
	if len(got) != 1 || got[0].Pid != 42 {
		t.Fatalf("merged connections = %+v, want one row associated with PID 42", got)
	}
}

func TestListIncludesOwnedTCPAndUDPSockets(t *testing.T) {
	tcpListener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcpListener.Close()

	udpSocket, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udpSocket.Close()

	connections, err := List()
	if err != nil {
		t.Fatal(err)
	}
	pid := int32(os.Getpid())
	tcpPort := uint32(tcpListener.Addr().(*net.TCPAddr).Port)
	udpPort := uint32(udpSocket.LocalAddr().(*net.UDPAddr).Port)
	foundTCP, foundUDP := false, false
	for _, connection := range connections {
		if connection.PID != pid || connection.LocalIP != "127.0.0.1" {
			continue
		}
		switch {
		case connection.Protocol == "tcp" && connection.LocalPort == tcpPort:
			foundTCP = true
		case connection.Protocol == "udp" && connection.LocalPort == udpPort:
			foundUDP = true
		}
	}
	if !foundTCP || !foundUDP {
		t.Fatalf("owned sockets missing: tcp=%t udp=%t", foundTCP, foundUDP)
	}
}

func appendNetlinkMessage(buffer []byte, messageType uint16, payload []byte) []byte {
	start := len(buffer)
	length := 16 + len(payload)
	alignedLength := (length + 3) &^ 3
	buffer = append(buffer, make([]byte, alignedLength)...)
	binary.NativeEndian.PutUint32(buffer[start:start+4], uint32(length))
	binary.NativeEndian.PutUint16(buffer[start+4:start+6], messageType)
	copy(buffer[start+16:start+length], payload)
	return buffer
}
