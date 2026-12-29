package process

import (
	"sort"

	"github.com/selimstone/procmosaic/internal/model"
)

type TreeNode struct {
	Process  model.Process `json:"process"`
	Children []*TreeNode   `json:"children"`
	Detached bool          `json:"detached,omitempty"`
}

// BuildTree returns every unique process exactly once. Normal roots and
// processes whose parent is no longer visible are listed first. Components
// that can only be reached through malformed parent cycles are retained as
// detached roots instead of silently disappearing.
func BuildTree(processes []model.Process) []*TreeNode {
	byPID := make(map[int32]model.Process, len(processes))
	for _, item := range processes {
		// A PID should be unique in a live process listing. Keep the first
		// record if malformed input contains duplicates.
		if _, exists := byPID[item.PID]; !exists {
			byPID[item.PID] = item
		}
	}

	children := make(map[int32][]int32, len(byPID))
	ids := make([]int32, 0, len(byPID))
	for pid, item := range byPID {
		ids = append(ids, pid)
		if item.PPID != 0 {
			children[item.PPID] = append(children[item.PPID], pid)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for parentPID := range children {
		sort.Slice(children[parentPID], func(i, j int) bool {
			return children[parentPID][i] < children[parentPID][j]
		})
	}

	rootIDs := make([]int32, 0)
	for pid, item := range byPID {
		_, parentExists := byPID[item.PPID]
		if item.PPID == 0 || !parentExists {
			rootIDs = append(rootIDs, pid)
		}
	}
	sort.Slice(rootIDs, func(i, j int) bool { return rootIDs[i] < rootIDs[j] })

	visited := make(map[int32]bool, len(byPID))
	roots := make([]*TreeNode, 0, len(rootIDs))
	for _, pid := range rootIDs {
		if visited[pid] {
			continue
		}
		roots = append(roots, buildNode(byPID[pid], byPID, children, visited, false))
	}

	// Any remaining nodes belong to a component with a parent cycle. Keep
	// that component visible and mark its root as detached.
	for _, pid := range ids {
		if visited[pid] {
			continue
		}
		roots = append(roots, buildNode(byPID[pid], byPID, children, visited, true))
	}

	return roots
}

// BuildSubtree returns the selected process and all descendants visible in
// the supplied process listing. A visited set prevents malformed cycles from
// causing infinite recursion.
func BuildSubtree(processes []model.Process, pid int32) []*TreeNode {
	byPID := make(map[int32]model.Process, len(processes))
	for _, item := range processes {
		if _, exists := byPID[item.PID]; !exists {
			byPID[item.PID] = item
		}
	}

	root, exists := byPID[pid]
	if !exists {
		return nil
	}

	children := make(map[int32][]int32, len(byPID))
	for childPID, item := range byPID {
		if item.PPID != 0 {
			children[item.PPID] = append(children[item.PPID], childPID)
		}
	}
	for parentPID := range children {
		sort.Slice(children[parentPID], func(i, j int) bool {
			return children[parentPID][i] < children[parentPID][j]
		})
	}

	return []*TreeNode{buildNode(root, byPID, children, make(map[int32]bool), false)}
}

func buildNode(
	item model.Process,
	byPID map[int32]model.Process,
	children map[int32][]int32,
	visited map[int32]bool,
	detached bool,
) *TreeNode {
	visited[item.PID] = true
	node := &TreeNode{
		Process:  item,
		Children: make([]*TreeNode, 0),
		Detached: detached,
	}

	for _, childPID := range children[item.PID] {
		if visited[childPID] {
			continue
		}
		child, exists := byPID[childPID]
		if !exists {
			continue
		}
		node.Children = append(node.Children, buildNode(child, byPID, children, visited, false))
	}

	return node
}
