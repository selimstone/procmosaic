package analysis

import (
	"reflect"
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
	for _, change := range diff.Processes {
		counts[change.Type]++
	}
	for _, change := range diff.Connections {
		counts["connection_"+change.Type]++
	}
	if counts["terminated"] != 1 || counts["new"] != 1 {
		t.Fatalf("unexpected process diff: %#v", diff.Processes)
	}
	if counts["connection_removed"] != 1 || counts["connection_new"] != 1 {
		t.Fatalf("unexpected connection diff: %#v", diff.Connections)
	}
}

func TestCompareDetectsPIDReuseBeforeOtherChanges(t *testing.T) {
	before := snapshot.Snapshot{Processes: []model.Process{
		{PID: 9, PPID: 1, StartTime: "before", Executable: "/bin/old"},
	}}
	after := snapshot.Snapshot{Processes: []model.Process{
		{PID: 9, PPID: 2, StartTime: "after", Executable: "/bin/new"},
	}}

	diff := Compare(before, after)
	if len(diff.Processes) != 1 || diff.Processes[0].Type != "pid_reused" {
		t.Fatalf("expected PID reuse to take precedence, got %#v", diff.Processes)
	}
	if diff.Processes[0].Message == "" {
		t.Fatal("PID reuse finding should explain its evidence")
	}
}

func TestCompareReportsAllChangesForSameProcess(t *testing.T) {
	before := snapshot.Snapshot{Processes: []model.Process{
		{PID: 9, PPID: 1, Name: "old-name", StartTime: "same", Executable: "/bin/old"},
	}}
	after := snapshot.Snapshot{Processes: []model.Process{
		{PID: 9, PPID: 2, Name: "new-name", StartTime: "same", Executable: "/bin/new"},
	}}

	diff := Compare(before, after)
	want := []string{"executable_changed", "name_changed", "parent_changed"}
	got := make([]string, 0, len(diff.Processes))
	for _, change := range diff.Processes {
		got = append(got, change.Type)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got change types %v, want %v", got, want)
	}
}

func TestCompareMarksIncompleteProcessIdentity(t *testing.T) {
	before := snapshot.Snapshot{Processes: []model.Process{
		{PID: 9, StartTime: "", Executable: "/bin/app"},
	}}
	after := snapshot.Snapshot{Processes: []model.Process{
		{PID: 9, StartTime: "2026-12-29T10:00:00Z", Executable: "/bin/app"},
	}}

	diff := Compare(before, after)
	if len(diff.Processes) != 1 || diff.Processes[0].Type != "identity_uncertain" {
		t.Fatalf("expected incomplete identity warning, got %#v", diff.Processes)
	}
}

func TestCompareOutputOrderIsDeterministic(t *testing.T) {
	before := snapshot.Snapshot{Connections: []model.Connection{
		{Protocol: "udp", LocalPort: 53, PID: 2},
		{Protocol: "tcp", LocalPort: 80, PID: 1},
	}}
	after := snapshot.Snapshot{Connections: []model.Connection{
		{Protocol: "udp", LocalPort: 5353, PID: 4},
		{Protocol: "tcp", LocalPort: 443, PID: 3},
	}}

	first := Compare(before, after)
	for i := 0; i < 20; i++ {
		if next := Compare(before, after); !reflect.DeepEqual(first, next) {
			t.Fatalf("diff output changed between identical runs: %#v != %#v", first, next)
		}
	}
}
