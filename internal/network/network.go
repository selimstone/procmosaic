package network

import (
	"fmt"
	"sort"

	"github.com/selimstone/procmosaic/internal/model"
	gnet "github.com/shirou/gopsutil/v4/net"
	gproc "github.com/shirou/gopsutil/v4/process"
)

func List() ([]model.Connection, error) {
	connections, err := gnet.Connections("all")
	if err != nil {
		return nil, fmt.Errorf("network connection inspection unavailable: %w", err)
	}

	names := make(map[int32]string)
	nameLookups := make(map[int32]bool)
	items := make([]model.Connection, 0, len(connections))

	for _, connection := range connections {
		item, supported := convertConnection(connection, "")
		if !supported {
			// Connections("all") may include non-IP sockets. ProcMosaic's
			// connection model represents TCP and UDP only.
			continue
		}

		if connection.Pid > 0 {
			if !nameLookups[connection.Pid] {
				nameLookups[connection.Pid] = true
				process, processErr := gproc.NewProcess(connection.Pid)
				if processErr == nil {
					if name, nameErr := process.Name(); nameErr == nil {
						names[connection.Pid] = name
					}
				}
			}
			item.ProcessName = names[connection.Pid]
		}

		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		left, right := items[i], items[j]
		if left.PID != right.PID {
			return left.PID < right.PID
		}
		if left.Protocol != right.Protocol {
			return left.Protocol < right.Protocol
		}
		if left.LocalIP != right.LocalIP {
			return left.LocalIP < right.LocalIP
		}
		if left.LocalPort != right.LocalPort {
			return left.LocalPort < right.LocalPort
		}
		if left.RemoteIP != right.RemoteIP {
			return left.RemoteIP < right.RemoteIP
		}
		if left.RemotePort != right.RemotePort {
			return left.RemotePort < right.RemotePort
		}
		return left.State < right.State
	})

	return items, nil
}

// convertConnection accepts only IPv4/IPv6 TCP or UDP sockets. This prevents
// Unix-domain sockets or unknown socket types from being mislabeled as TCP.
func convertConnection(connection gnet.ConnectionStat, processName string) (model.Connection, bool) {
	if !isInternetFamily(connection.Family) {
		return model.Connection{}, false
	}

	protocol, ok := socketProtocol(connection.Type)
	if !ok {
		return model.Connection{}, false
	}

	return model.Connection{
		Protocol:    protocol,
		LocalIP:     connection.Laddr.IP,
		LocalPort:   connection.Laddr.Port,
		RemoteIP:    connection.Raddr.IP,
		RemotePort:  connection.Raddr.Port,
		State:       connection.Status,
		PID:         connection.Pid,
		ProcessName: processName,
	}, true
}

func isInternetFamily(family uint32) bool {
	// AF_INET is 2. AF_INET6 is 10 on Linux and 23 on Windows.
	return family == 2 || family == 10 || family == 23
}

func socketProtocol(socketType uint32) (string, bool) {
	switch socketType {
	case 1: // SOCK_STREAM
		return "tcp", true
	case 2: // SOCK_DGRAM
		return "udp", true
	default:
		return "", false
	}
}

func FilterByPID(items []model.Connection, pid int32) []model.Connection {
	out := make([]model.Connection, 0)
	for _, item := range items {
		if item.PID == pid {
			out = append(out, item)
		}
	}
	return out
}

func PermissionHint() string {
	return "Process ownership is best-effort; some connections may have PID 0 or an unavailable process name depending on operating-system permissions."
}
