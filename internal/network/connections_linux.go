//go:build linux

package network

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sort"

	gnet "github.com/shirou/gopsutil/v4/net"
	"golang.org/x/sys/unix"
)

type connectionIdentity struct {
	family     uint32
	socketType uint32
	localIP    string
	localPort  uint32
	remoteIP   string
	remotePort uint32
}

func platformConnections() ([]gnet.ConnectionStat, error) {
	procConnections, procErr := gnet.ConnectionsWithoutUids("all")
	diagConnections, diagErr := socketDiagnostics()
	if diagErr != nil {
		if procErr != nil {
			return nil, fmt.Errorf("socket diagnostics and procfs collection failed: %w", errors.Join(diagErr, procErr))
		}
		return procConnections, nil
	}
	if procErr != nil {
		return diagConnections, nil
	}
	return mergeSocketConnections(diagConnections, procConnections), nil
}

func socketDiagnostics() ([]gnet.ConnectionStat, error) {
	items := make([]gnet.ConnectionStat, 0)
	for _, family := range []uint8{unix.AF_INET, unix.AF_INET6} {
		for _, protocol := range []uint8{unix.IPPROTO_TCP, unix.IPPROTO_UDP} {
			connections, err := dumpSocketDiagnostics(family, protocol)
			if err != nil {
				return nil, fmt.Errorf("dump family %d protocol %d: %w", family, protocol, err)
			}
			items = append(items, connections...)
		}
	}
	return items, nil
}

func dumpSocketDiagnostics(family, protocol uint8) ([]gnet.ConnectionStat, error) {
	fd, err := unix.Socket(unix.AF_NETLINK, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, unix.NETLINK_SOCK_DIAG)
	if err != nil {
		return nil, err
	}
	defer unix.Close(fd)

	if err := unix.Bind(fd, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}); err != nil {
		return nil, err
	}

	request := make([]byte, 72)
	binary.NativeEndian.PutUint32(request[0:4], uint32(len(request)))
	binary.NativeEndian.PutUint16(request[4:6], unix.SOCK_DIAG_BY_FAMILY)
	binary.NativeEndian.PutUint16(request[6:8], unix.NLM_F_REQUEST|unix.NLM_F_DUMP)
	binary.NativeEndian.PutUint32(request[8:12], 1)
	request[16] = family
	request[17] = protocol
	binary.NativeEndian.PutUint32(request[20:24], ^uint32(0))
	binary.NativeEndian.PutUint32(request[64:68], ^uint32(0))
	binary.NativeEndian.PutUint32(request[68:72], ^uint32(0))

	if err := unix.Sendto(fd, request, 0, &unix.SockaddrNetlink{Family: unix.AF_NETLINK}); err != nil {
		return nil, err
	}

	items := make([]gnet.ConnectionStat, 0)
	buffer := make([]byte, 1<<20)
	for {
		n, _, err := unix.Recvfrom(fd, buffer, 0)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			return nil, err
		}
		messages, done, err := parseDiagDatagram(buffer[:n], family, protocol)
		if err != nil {
			return nil, err
		}
		items = append(items, messages...)
		if done {
			return items, nil
		}
	}
}

func parseDiagDatagram(data []byte, family, protocol uint8) ([]gnet.ConnectionStat, bool, error) {
	items := make([]gnet.ConnectionStat, 0)
	for len(data) >= 16 {
		messageLength := int(binary.NativeEndian.Uint32(data[:4]))
		if messageLength < 16 || messageLength > len(data) {
			return nil, false, fmt.Errorf("invalid netlink message length %d", messageLength)
		}

		messageType := binary.NativeEndian.Uint16(data[4:6])
		payload := data[16:messageLength]
		switch messageType {
		case unix.NLMSG_DONE:
			return items, true, nil
		case unix.NLMSG_ERROR:
			if len(payload) < 4 {
				return nil, false, errors.New("short netlink error response")
			}
			code := int32(binary.NativeEndian.Uint32(payload[:4]))
			if code != 0 {
				return nil, false, unix.Errno(-code)
			}
		case unix.SOCK_DIAG_BY_FAMILY:
			item, err := parseDiagMessage(payload, family, protocol)
			if err != nil {
				return nil, false, err
			}
			items = append(items, item)
		}

		alignedLength := (messageLength + 3) &^ 3
		if alignedLength > len(data) {
			if messageLength == len(data) {
				return items, false, nil
			}
			return nil, false, errors.New("truncated netlink message alignment")
		}
		data = data[alignedLength:]
	}
	if len(data) != 0 {
		return nil, false, errors.New("trailing bytes in netlink response")
	}
	return items, false, nil
}

func parseDiagMessage(data []byte, family, protocol uint8) (gnet.ConnectionStat, error) {
	if len(data) < 72 {
		return gnet.ConnectionStat{}, fmt.Errorf("short inet_diag_msg: %d bytes", len(data))
	}
	if data[0] != family {
		return gnet.ConnectionStat{}, fmt.Errorf("unexpected address family %d", data[0])
	}

	addressLength := 16
	if family == unix.AF_INET {
		addressLength = 4
	}
	localIP := net.IP(data[8 : 8+addressLength]).String()
	remoteIP := net.IP(data[24 : 24+addressLength]).String()
	protocolName, socketType := "udp", uint32(2)
	if protocol == unix.IPPROTO_TCP {
		protocolName, socketType = "tcp", 1
	}

	state := ""
	if protocolName == "tcp" {
		state = tcpStateName(data[1])
	}
	return gnet.ConnectionStat{
		Family: uint32(family),
		Type:   socketType,
		Laddr:  gnet.Addr{IP: localIP, Port: uint32(binary.BigEndian.Uint16(data[4:6]))},
		Raddr:  gnet.Addr{IP: remoteIP, Port: uint32(binary.BigEndian.Uint16(data[6:8]))},
		Status: state,
	}, nil
}

func tcpStateName(state byte) string {
	names := [...]string{
		"",
		"ESTABLISHED",
		"SYN_SENT",
		"SYN_RECV",
		"FIN_WAIT1",
		"FIN_WAIT2",
		"TIME_WAIT",
		"CLOSE",
		"CLOSE_WAIT",
		"LAST_ACK",
		"LISTEN",
		"CLOSING",
		"NEW_SYN_RECV",
	}
	if int(state) >= len(names) {
		return ""
	}
	return names[state]
}

func mergeSocketConnections(diagConnections, procConnections []gnet.ConnectionStat) []gnet.ConnectionStat {
	owners := make(map[connectionIdentity]map[int32]struct{}, len(procConnections))
	for _, connection := range procConnections {
		identity := identifyConnection(connection)
		if owners[identity] == nil {
			owners[identity] = make(map[int32]struct{})
		}
		if connection.Pid > 0 {
			owners[identity][connection.Pid] = struct{}{}
		}
	}

	items := make([]gnet.ConnectionStat, 0, len(diagConnections)+len(procConnections))
	seen := make(map[connectionIdentity]map[int32]struct{}, len(diagConnections)+len(procConnections))
	appendUnique := func(connection gnet.ConnectionStat) {
		identity := identifyConnection(connection)
		if seen[identity] == nil {
			seen[identity] = make(map[int32]struct{})
		}
		if _, ok := seen[identity][connection.Pid]; ok {
			return
		}
		seen[identity][connection.Pid] = struct{}{}
		items = append(items, connection)
	}

	for _, connection := range diagConnections {
		identity := identifyConnection(connection)
		pids := make([]int32, 0, len(owners[identity]))
		for pid := range owners[identity] {
			pids = append(pids, pid)
		}
		sort.Slice(pids, func(i, j int) bool { return pids[i] < pids[j] })
		if len(pids) == 0 {
			appendUnique(connection)
			continue
		}
		for _, pid := range pids {
			connection.Pid = pid
			appendUnique(connection)
		}
	}
	for _, connection := range procConnections {
		appendUnique(connection)
	}
	return items
}

func identifyConnection(connection gnet.ConnectionStat) connectionIdentity {
	return connectionIdentity{
		family:     connection.Family,
		socketType: connection.Type,
		localIP:    connection.Laddr.IP,
		localPort:  connection.Laddr.Port,
		remoteIP:   connection.Raddr.IP,
		remotePort: connection.Raddr.Port,
	}
}
