package network

import (
	"fmt"
	"strings"

	"github.com/selimstone/procmosaic/internal/model"
	gnet "github.com/shirou/gopsutil/v4/net"
	gproc "github.com/shirou/gopsutil/v4/process"
)

func List() ([]model.Connection, error) {
	conns, err := gnet.Connections("all")
	if err != nil {
		return nil, fmt.Errorf("network connection inspection unavailable: %w", err)
	}
	names := make(map[int32]string)
	items := make([]model.Connection, 0, len(conns))
	for _, c := range conns {
		name := names[c.Pid]
		if c.Pid != 0 && name == "" {
			p, err := gproc.NewProcess(c.Pid)
			if err == nil {
				if v, err := p.Name(); err == nil {
					name = v
					names[c.Pid] = name
				}
			}
		}
		protocol := "tcp"
		if c.Type == 2 {
			protocol = "udp"
		}
		items = append(items, model.Connection{
			Protocol:    protocol,
			LocalIP:     c.Laddr.IP,
			LocalPort:   c.Laddr.Port,
			RemoteIP:    c.Raddr.IP,
			RemotePort:  c.Raddr.Port,
			State:       c.Status,
			PID:         c.Pid,
			ProcessName: name,
		})
	}
	return items, nil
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
	return strings.TrimSpace("Process ownership may be unavailable due to operating-system permissions.")
}
