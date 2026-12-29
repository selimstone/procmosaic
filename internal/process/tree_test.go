package process

import (
	"testing"

	"github.com/selimstone/procmosaic/internal/model"
)

func TestBuildTreeAndCyclePrevention(t *testing.T) {
	processes := []model.Process{
		{PID: 1, PPID: 0, Name: "init"},
		{PID: 2, PPID: 1, Name: "child"},
		{PID: 3, PPID: 2, Name: "grandchild"},
		{PID: 4, PPID: 4, Name: "cycle"},
	}
	roots := BuildTree(processes)
	if len(roots) != 1 {
		t.Fatalf("got %d roots, want 1; malformed cycle should not become a root", len(roots))
	}
	foundChild := false
	for _, root := range roots {
		if root.Process.PID == 1 && len(root.Children) == 1 {
			if len(root.Children[0].Children) == 1 {
				foundChild = true
			}
		}
	}
	if !foundChild {
		t.Fatal("tree did not contain the nested child relationship")
	}
}

func TestBuildSubtree(t *testing.T) {
	processes := []model.Process{
		{PID: 10, PPID: 0},
		{PID: 20, PPID: 10},
		{PID: 30, PPID: 20},
	}
	roots := BuildSubtree(processes, 10)
	if len(roots) != 1 || len(roots[0].Children) != 1 || len(roots[0].Children[0].Children) != 1 {
		t.Fatalf("unexpected subtree: %#v", roots)
	}
}
