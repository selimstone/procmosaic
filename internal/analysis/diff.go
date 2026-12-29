package analysis

import (
	"fmt"
	"sort"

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

// Compare correlates processes by PID and uses start time to distinguish a
// continuing process from PID reuse. Missing start times are treated as
// incomplete evidence, not as proof that a process was replaced.
func Compare(before, after snapshot.Snapshot) Diff {
	diff := Diff{
		BeforeFile:  before.CreatedAt,
		AfterFile:   after.CreatedAt,
		Processes:   make([]ProcessChange, 0),
		Connections: make([]ConnectionChange, 0),
	}

	oldByPID := indexProcesses(before.Processes)
	newByPID := indexProcesses(after.Processes)
	pids := make(map[int32]struct{}, len(oldByPID)+len(newByPID))
	for pid := range oldByPID {
		pids[pid] = struct{}{}
	}
	for pid := range newByPID {
		pids[pid] = struct{}{}
	}

	orderedPIDs := make([]int32, 0, len(pids))
	for pid := range pids {
		orderedPIDs = append(orderedPIDs, pid)
	}
	sort.Slice(orderedPIDs, func(i, j int) bool { return orderedPIDs[i] < orderedPIDs[j] })

	for _, pid := range orderedPIDs {
		oldProcess, hadBefore := oldByPID[pid]
		newProcess, hasAfter := newByPID[pid]

		switch {
		case !hadBefore && hasAfter:
			current := newProcess
			diff.Processes = append(diff.Processes, ProcessChange{
				Type: "new", PID: pid, After: &current,
			})
			continue
		case hadBefore && !hasAfter:
			previous := oldProcess
			diff.Processes = append(diff.Processes, ProcessChange{
				Type: "terminated", PID: pid, Before: &previous,
			})
			continue
		case !hadBefore || !hasAfter:
			continue
		}

		previous := oldProcess
		current := newProcess

		if previous.StartTime != "" && current.StartTime != "" &&
			previous.StartTime != current.StartTime {
			diff.Processes = append(diff.Processes, ProcessChange{
				Type:   "pid_reused",
				PID:    pid,
				Before: &previous,
				After:  &current,
				Message: "The process start time changed while the PID stayed the same; " +
					"the original process has likely exited and the PID has been reused.",
			})
			continue
		}

		if (previous.StartTime == "") != (current.StartTime == "") {
			diff.Processes = append(diff.Processes, ProcessChange{
				Type:    "identity_uncertain",
				PID:     pid,
				Before:  &previous,
				After:   &current,
				Message: "A start time is missing in one snapshot, so PID reuse cannot be ruled out.",
			})
		}

		if previous.Executable != "" && current.Executable != "" &&
			previous.Executable != current.Executable {
			diff.Processes = append(diff.Processes, ProcessChange{
				Type: "executable_changed", PID: pid, Before: &previous, After: &current,
			})
		}
		if previous.PPID != current.PPID {
			diff.Processes = append(diff.Processes, ProcessChange{
				Type: "parent_changed", PID: pid, Before: &previous, After: &current,
			})
		}
		if previous.Name != "" && current.Name != "" && previous.Name != current.Name {
			diff.Processes = append(diff.Processes, ProcessChange{
				Type: "name_changed", PID: pid, Before: &previous, After: &current,
			})
		}
	}

	diff.Connections = compareConnections(before.Connections, after.Connections)

	sort.Slice(diff.Processes, func(i, j int) bool {
		if diff.Processes[i].PID != diff.Processes[j].PID {
			return diff.Processes[i].PID < diff.Processes[j].PID
		}
		return diff.Processes[i].Type < diff.Processes[j].Type
	})

	return diff
}

func indexProcesses(items []model.Process) map[int32]model.Process {
	indexed := make(map[int32]model.Process, len(items))
	for _, item := range items {
		// A real process snapshot has one record per PID. If a malformed
		// snapshot contains duplicates, preserve the first record.
		if _, exists := indexed[item.PID]; !exists {
			indexed[item.PID] = item
		}
	}
	return indexed
}

func compareConnections(before, after []model.Connection) []ConnectionChange {
	oldConnections := connectionSet(before)
	newConnections := connectionSet(after)

	oldKeys := sortedConnectionKeys(oldConnections)
	newKeys := sortedConnectionKeys(newConnections)

	changes := make([]ConnectionChange, 0)
	for _, key := range oldKeys {
		if _, exists := newConnections[key]; !exists {
			previous := oldConnections[key]
			changes = append(changes, ConnectionChange{Type: "removed", Before: &previous})
		}
	}
	for _, key := range newKeys {
		if _, exists := oldConnections[key]; !exists {
			current := newConnections[key]
			changes = append(changes, ConnectionChange{Type: "new", After: &current})
		}
	}
	return changes
}

func connectionSet(items []model.Connection) map[string]model.Connection {
	out := make(map[string]model.Connection, len(items))
	for _, item := range items {
		out[connectionKey(item)] = item
	}
	return out
}

func sortedConnectionKeys(items map[string]model.Connection) []string {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func connectionKey(item model.Connection) string {
	return fmt.Sprintf("%s|%s|%d|%s|%d|%s|%d",
		item.Protocol, item.LocalIP, item.LocalPort, item.RemoteIP,
		item.RemotePort, item.State, item.PID)
}
