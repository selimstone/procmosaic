package analysis

import (
	"testing"

	"github.com/selimstone/procmosaic/internal/model"
	"github.com/selimstone/procmosaic/internal/snapshot"
)

func TestCompareDetectsProcessAndConnectionChanges(t *testing.T) {
	before := snapshot.Snapshot{
		Processes: []model.Process{
			{PID: 1, PPID: 0, Name: "init", StartTime: "a", Executable: "/sbin/init"},
			{PID: 2, PPID: 1, Name: "old", StartTime: "b", Executable: "/bin/old"},
		},
		Connections: []model.Connection{{Protocol: "tcp", LocalIP: "127.0.0.1", LocalPort: 80, PID: 1}},
	}
	after := snapshot.Snapshot{
		Processes: []model.Process{
			{PID: 1, PPID: 0, Name: "init", StartTime: "a", Executable: "/sbin/init"},
			{PID: 3, PPID: 1, Name: "new", StartTime: "c", Executable: "/bin/new"},
		},
		Connections: []model.Connection{{Protocol: "tcp", LocalIP: "127.0.0.1", LocalPort: 443, PID: 3}},
	}
	diff := Compare(before, after)
	counts := map[string]int{}
	for _, c := range diff.Processes {
		counts[c.Type]++
	}
	for _, c := range diff.Connections {
		counts["connection_"+c.Type]++
	}
	if counts["terminated"] != 1 || counts["new"] != 1 {
		t.Fatalf("unexpected process diff: %#v", diff.Processes)
	}
	if counts["connection_removed"] != 1 || counts["connection_new"] != 1 {
		t.Fatalf("unexpected connection diff: %#v", diff.Connections)
	}
}

func TestCompareDetectsPIDReuseAndParentChange(t *testing.T) {
	before := snapshot.Snapshot{Processes: []model.Process{{PID: 9, PPID: 1, StartTime: "before", Executable: "/bin/app"}}}
	after := snapshot.Snapshot{Processes: []model.Process{{PID: 9, PPID: 2, StartTime: "after", Executable: "/bin/app"}}}
	diff := Compare(before, after)
	if len(diff.Processes) != 1 || diff.Processes[0].Type != "parent_changed" {
		t.Fatalf("expected parent_changed before reused-start handling: %#v", diff.Processes)
	}
}
