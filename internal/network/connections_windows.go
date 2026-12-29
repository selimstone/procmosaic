//go:build windows

package network

import gnet "github.com/shirou/gopsutil/v4/net"

func platformConnections() ([]gnet.ConnectionStat, error) {
	return gnet.Connections("all")
}
