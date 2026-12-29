package analysis

import (
	"fmt"

	"github.com/selimstone/procmosaic/internal/model"
	"github.com/selimstone/procmosaic/internal/snapshot"
)

type ProcessChange struct {
	Type    string         `json:"type"`
	PID     int32          `json:"pid"`
	Before  *model.Process `json:"before,omitempty"`
	After   *model.Process `json:"after,omitempty"`
	Message string         `json:"message,omitempty"`
}

type ConnectionChange struct {
	Type   string            `json:"type"`
	Before *model.Connection `json:"before,omitempty"`
	After  *model.Connection `json:"after,omitempty"`
}

type Diff struct {
	BeforeFile  string             `json:"before_file"`
	AfterFile   string             `json:"after_file"`
	Processes   []ProcessChange    `json:"process_changes"`
	Connections []ConnectionChange `json:"network_connection_changes"`
}

func ProcessKey(p model.Process) string {
	return fmt.Sprintf("%d|%s|%s", p.PID, p.StartTime, p.Executable)
}

func Compare(before, after snapshot.Snapshot) Diff {
	d := Diff{
		BeforeFile:  before.CreatedAt,
		AfterFile:   after.CreatedAt,
		Processes:   make([]ProcessChange, 0),
		Connections: make([]ConnectionChange, 0),
	}
	oldByKey := make(map[string]model.Process)
	newByKey := make(map[string]model.Process)
	oldByPID := make(map[int32]model.Process)
	newByPID := make(map[int32]model.Process)
	for _, p := range before.Processes {
		oldByKey[ProcessKey(p)] = p
		oldByPID[p.PID] = p
	}
	for _, p := range after.Processes {
		newByKey[ProcessKey(p)] = p
		newByPID[p.PID] = p
	}
	matchedNew := make(map[string]bool)
	matchedOld := make(map[string]bool)

	for key := range oldByKey {
		if new, ok := newByKey[key]; ok {
			matchedOld[key] = true
			matchedNew[ProcessKey(new)] = true
		}
	}
	for pid, old := range oldByPID {
		if new, ok := newByPID[pid]; ok {
			oldKey, newKey := ProcessKey(old), ProcessKey(new)
			if matchedOld[oldKey] || matchedNew[newKey] {
				continue
			}
			if old.Executable != new.Executable && old.Executable != "" && new.Executable != "" {
				d.Processes = append(d.Processes, ProcessChange{Type: "executable_changed", PID: pid, Before: &old, After: &new})
			} else if old.PPID != new.PPID {
				d.Processes = append(d.Processes, ProcessChange{Type: "parent_changed", PID: pid, Before: &old, After: &new})
			} else if old.StartTime != new.StartTime {
				d.Processes = append(d.Processes, ProcessChange{Type: "pid_reused", PID: pid, Before: &old, After: &new})
			}
			matchedOld[oldKey] = true
			matchedNew[newKey] = true
		}
	}
	for key, old := range oldByKey {
		if !matchedOld[key] {
			v := old
			d.Processes = append(d.Processes, ProcessChange{Type: "terminated", PID: old.PID, Before: &v})
		}
	}
	for key, new := range newByKey {
		if !matchedNew[key] {
			v := new
			d.Processes = append(d.Processes, ProcessChange{Type: "new", PID: new.PID, After: &v})
		}
	}

	oldConns := connectionSet(before.Connections)
	newConns := connectionSet(after.Connections)
	for key, old := range oldConns {
		if _, ok := newConns[key]; !ok {
			v := old
			d.Connections = append(d.Connections, ConnectionChange{Type: "removed", Before: &v})
		}
	}
	for key, new := range newConns {
		if _, ok := oldConns[key]; !ok {
			v := new
			d.Connections = append(d.Connections, ConnectionChange{Type: "new", After: &v})
		}
	}
	return d
}

func connectionSet(items []model.Connection) map[string]model.Connection {
	out := make(map[string]model.Connection)
	for _, c := range items {
		key := fmt.Sprintf("%s|%s|%d|%s|%d|%s|%d", c.Protocol, c.LocalIP, c.LocalPort, c.RemoteIP, c.RemotePort, c.State, c.PID)
		out[key] = c
	}
	return out
}
