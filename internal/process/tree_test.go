package process

import (
	"testing"

	"github.com/selimstone/procmosaic/internal/model"
)

func TestBuildTreeRetainsCyclesAndOrphans(t *testing.T) {
	processes := []model.Process{
		{PID: 1, PPID: 0, Name: "init"},
		{PID: 2, PPID: 1, Name: "child"},
		{PID: 3, PPID: 2, Name: "grandchild"},
		{PID: 4, PPID: 4, Name: "self-cycle"},
		{PID: 5, PPID: 99, Name: "orphan"},
		{PID: 6, PPID: 7, Name: "cycle-a"},
		{PID: 7, PPID: 6, Name: "cycle-b"},
	}

	roots := BuildTree(processes)
	if len(roots) != 4 {
		t.Fatalf("got %d roots, want normal root, orphan, and two detached cycle components", len(roots))
	}

	seen := make(map[int32]bool)
	var walk func(*TreeNode)
	walk = func(node *TreeNode) {
		if seen[node.Process.PID] {
			t.Fatalf("PID %d appears more than once in the tree", node.Process.PID)
		}
		seen[node.Process.PID] = true
		for _, child := range node.Children {
			walk(child)
		}
	}
	for _, root := range roots {
		walk(root)
	}

	if len(seen) != len(processes) {
		t.Fatalf("tree contains %d of %d processes", len(seen), len(processes))
	}
	if roots[0].Process.PID != 1 || roots[1].Process.PID != 5 {
		t.Fatalf("unexpected normal root order: %#v", roots)
	}
	if !roots[2].Detached || !roots[3].Detached {
		t.Fatal("both cycle component roots should be marked detached")
	}
	if roots[2].Process.PID != 4 || roots[3].Process.PID != 6 {
		t.Fatalf("unexpected detached component roots: %d and %d", roots[2].Process.PID, roots[3].Process.PID)
	}
}

func TestBuildTreeAndSubtreeAreDeterministic(t *testing.T) {
	processes := []model.Process{
		{PID: 30, PPID: 20, Name: "grandchild"},
		{PID: 20, PPID: 10, Name: "child"},
		{PID: 10, PPID: 0, Name: "root"},
	}
	roots := BuildTree(processes)
	if len(roots) != 1 || roots[0].Process.PID != 10 {
		t.Fatalf("unexpected roots: %#v", roots)
	}
	if len(roots[0].Children) != 1 || roots[0].Children[0].Process.PID != 20 {
		t.Fatalf("unexpected child: %#v", roots[0].Children)
	}

	subtree := BuildSubtree(processes, 20)
	if len(subtree) != 1 || subtree[0].Process.PID != 20 ||
		len(subtree[0].Children) != 1 || subtree[0].Children[0].Process.PID != 30 {
		t.Fatalf("unexpected subtree: %#v", subtree)
	}
	if got := BuildSubtree(processes, 999); len(got) != 0 {
		t.Fatalf("unknown PID should return no subtree, got %#v", got)
	}
}

func TestBuildSubtreePreventsCycles(t *testing.T) {
	processes := []model.Process{
		{PID: 10, PPID: 20, Name: "first"},
		{PID: 20, PPID: 10, Name: "second"},
	}
	roots := BuildSubtree(processes, 10)
	if len(roots) != 1 || roots[0].Process.PID != 10 ||
		len(roots[0].Children) != 1 || roots[0].Children[0].Process.PID != 20 ||
		len(roots[0].Children[0].Children) != 0 {
		t.Fatalf("unexpected cyclic subtree: %#v", roots)
	}
}
