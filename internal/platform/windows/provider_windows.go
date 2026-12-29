//go:build windows

package windows

import (
	"fmt"
	"time"

	"github.com/selimstone/procmosaic/internal/model"
	"github.com/shirou/gopsutil/v4/process"
)

type Provider struct{}

func (Provider) List() ([]model.Process, error) {
	pids, err := process.Pids()
	if err != nil {
		return nil, err
	}
	items := make([]model.Process, 0, len(pids))
	for _, pid := range pids {
		item, err := inspect(pid)
		if err != nil {
			items = append(items, model.Process{PID: pid, Warning: err.Error()})
			continue
		}
		items = append(items, item)
	}
	return items, nil
}

func (p Provider) Inspect(pid int32) (model.Process, error) {
	return inspect(pid)
}

func inspect(pid int32) (model.Process, error) {
	p, err := process.NewProcess(pid)
	if err != nil {
		return model.Process{PID: pid, Warning: err.Error()}, err
	}
	item := model.Process{PID: pid}
	if v, err := p.Ppid(); err == nil {
		item.PPID = v
	} else {
		item.Warning = fmt.Sprintf("PPID unavailable: %v", err)
	}
	if v, err := p.Name(); err == nil {
		item.Name = v
	} else if item.Warning == "" {
		item.Warning = fmt.Sprintf("process name unavailable: %v", err)
	}
	if v, err := p.Exe(); err == nil {
		item.Executable = v
	}
	if v, err := p.Username(); err == nil {
		item.Username = v
	}
	if v, err := p.CreateTime(); err == nil {
		item.StartTime = formatTime(v)
	}
	if v, err := p.Status(); err == nil && len(v) > 0 {
		item.Status = v[0]
	}
	return item, nil
}

func formatTime(ms int64) string {
	if ms <= 0 {
		return ""
	}
	return time.UnixMilli(ms).UTC().Format(time.RFC3339Nano)
}
