package process

import (
	"sort"

	"github.com/selimstone/procmosaic/internal/model"
)

type TreeNode struct {
	Process  model.Process `json:"process"`
	Children []*TreeNode   `json:"children"`
}

func BuildTree(processes []model.Process) []*TreeNode {
	byPID := make(map[int32]model.Process, len(processes))
	children := make(map[int32][]int32)
	for _, p := range processes {
		byPID[p.PID] = p
		if p.PPID != 0 {
			children[p.PPID] = append(children[p.PPID], p.PID)
		}
	}
	for pid := range children {
		sort.Slice(children[pid], func(i, j int) bool { return children[pid][i] < children[pid][j] })
	}

	rootPIDs := make([]int32, 0)
	for _, p := range processes {
		if p.PPID == 0 || byPID[p.PPID].PID == 0 {
			rootPIDs = append(rootPIDs, p.PID)
		}
	}
	sort.Slice(rootPIDs, func(i, j int) bool { return rootPIDs[i] < rootPIDs[j] })

	roots := make([]*TreeNode, 0, len(rootPIDs))
	for _, pid := range rootPIDs {
		if p, ok := byPID[pid]; ok {
			roots = append(roots, buildNode(p, byPID, children, make(map[int32]bool)))
		}
	}
	return roots
}

func BuildSubtree(processes []model.Process, pid int32) []*TreeNode {
	filtered := make([]model.Process, 0)
	seen := make(map[int32]bool)
	byPID := make(map[int32]model.Process, len(processes))
	for _, p := range processes {
		byPID[p.PID] = p
	}
	current, ok := byPID[pid]
	if ok {
		seen[pid] = true
		filtered = append(filtered, current)
		var addDescendants func(int32)
		addDescendants = func(parentPID int32) {
			for _, p := range processes {
				if p.PPID == parentPID && !seen[p.PID] {
					seen[p.PID] = true
					filtered = append(filtered, p)
					addDescendants(p.PID)
				}
			}
		}
		addDescendants(pid)
	}
	if len(filtered) == 0 {
		return nil
	}
	return []*TreeNode{buildNode(current, byPID, childrenMap(filtered), make(map[int32]bool))}
}

func childrenMap(processes []model.Process) map[int32][]int32 {
	children := make(map[int32][]int32)
	for _, p := range processes {
		children[p.PPID] = append(children[p.PPID], p.PID)
	}
	return children
}

func buildNode(p model.Process, byPID map[int32]model.Process, children map[int32][]int32, seen map[int32]bool) *TreeNode {
	if seen[p.PID] {
		return &TreeNode{Process: p}
	}
	seen[p.PID] = true
	node := &TreeNode{Process: p}
	for _, childPID := range children[p.PID] {
		if seen[childPID] {
			continue
		}
		if child, ok := byPID[childPID]; ok {
			node.Children = append(node.Children, buildNode(child, byPID, children, seen))
		}
	}
	return node
}
