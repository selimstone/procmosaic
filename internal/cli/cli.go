package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/selimstone/procmosaic/internal/analysis"
	"github.com/selimstone/procmosaic/internal/integrity"
	"github.com/selimstone/procmosaic/internal/model"
	"github.com/selimstone/procmosaic/internal/network"
	"github.com/selimstone/procmosaic/internal/output"
	processpkg "github.com/selimstone/procmosaic/internal/process"
	"github.com/selimstone/procmosaic/internal/snapshot"
)

var version = "0.1.0-dev"

func Run(args []string) int {
	if len(args) == 0 {
		printHelp()
		return 0
	}
	switch args[0] {
	case "-h", "--help", "help":
		printHelp()
		return 0
	case "version", "--version":
		fmt.Printf("procmosaic %s\n", version)
		return 0
	case "processes":
		return processesCommand(args[1:])
	case "tree":
		return treeCommand(args[1:])
	case "inspect":
		return inspectCommand(args[1:])
	case "connections":
		return connectionsCommand(args[1:])
	case "hash":
		return hashCommand(args[1:])
	case "snapshot":
		return snapshotCommand(args[1:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\nRun 'procmosaic --help' for usage.\n", args[0])
		return 2
	}
}

func printHelp() {
	fmt.Print(`Usage:
  procmosaic <command> [flags]

Commands:
  processes             List running processes
  tree                  Display the process hierarchy
  inspect               Inspect one process
  connections          List local network connections
  hash                  Calculate SHA-256 and basic metadata for a file
  snapshot              Create or compare local snapshots
  version               Print the CLI version

Use 'procmosaic <command> --help' for command help.
`)
}

func processesCommand(args []string) int {
	fs := flag.NewFlagSet("processes", flag.ContinueOnError)
	format := fs.String("format", "text", "Output format: text or json")
	fs.SetOutput(os.Stdout)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	items, err := processpkg.NewProvider().List()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Process discovery failed: %v\n", err)
		return 1
	}
	if *format == "json" {
		if err := output.Write("json", items); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		return 0
	}
	fmt.Printf("%-8s %-8s %-24s %-12s %s\n", "PID", "PPID", "NAME", "STATUS", "EXECUTABLE")
	for _, p := range items {
		fmt.Printf("%-8d %-8d %-24s %-12s %s\n", p.PID, p.PPID, truncate(p.Name, 24), truncate(p.Status, 12), p.Executable)
	}
	return 0
}

func treeCommand(args []string) int {
	fs := flag.NewFlagSet("tree", flag.ContinueOnError)
	format := fs.String("format", "text", "Output format: text or json")
	pidValue := fs.Int("pid", 0, "Root process PID")
	fs.SetOutput(os.Stdout)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	items, err := processpkg.NewProvider().List()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Process discovery failed: %v\n", err)
		return 1
	}
	var roots []*processpkg.TreeNode
	if *pidValue != 0 {
		if err := processpkg.ValidatePID(*pidValue); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		roots = processpkg.BuildSubtree(items, int32(*pidValue))
		if len(roots) == 0 {
			fmt.Fprintf(os.Stderr, "PID %d was not found.\n", *pidValue)
			return 1
		}
	} else {
		roots = processpkg.BuildTree(items)
	}
	if *format == "json" {
		if err := output.Write("json", roots); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		return 0
	}
	for i, root := range roots {
		if i > 0 {
			fmt.Println()
		}
		renderTree(root, "", true)
	}
	return 0
}

func renderTree(node *processpkg.TreeNode, prefix string, root bool) {
	p := node.Process
	linePrefix := prefix
	if !root {
		linePrefix = prefix
	}
	name := p.Name
	if name == "" {
		name = "<unavailable>"
	}
	fmt.Printf("%s%s (PID %d, PPID %d)\n", linePrefix, name, p.PID, p.PPID)
	for i, child := range node.Children {
		last := i == len(node.Children)-1
		branch := "|-- "
		nextPrefix := prefix + "|   "
		if last {
			branch = "`-- "
			nextPrefix = prefix + "    "
		}
		fmt.Print(prefix + branch)
		renderTree(child, nextPrefix, false)
	}
}

func inspectCommand(args []string) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	pidValue := fs.Int("pid", 0, "Process PID")
	format := fs.String("format", "text", "Output format: text or json")
	fs.SetOutput(os.Stdout)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := processpkg.ValidatePID(*pidValue); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	provider := processpkg.NewProvider()
	p, err := provider.Inspect(int32(*pidValue))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Process inspection failed: %v\n", err)
		return 1
	}
	items, _ := provider.List()
	var parent *model.Process
	children := make([]model.Process, 0)
	for _, candidate := range items {
		if candidate.PID == p.PPID {
			q := candidate
			parent = &q
		}
		if candidate.PPID == p.PID {
			children = append(children, candidate)
		}
	}
	report := map[string]any{"process": p, "parent": parent, "children": children}
	if *format == "json" {
		return returnOutput(report)
	}
	fmt.Printf("PID: %d\nPPID: %d\nName: %s\nExecutable: %s\nUsername: %s\nStart time: %s\nStatus: %s\n",
		p.PID, p.PPID, unavailable(p.Name), unavailable(p.Executable), unavailable(p.Username), unavailable(p.StartTime), unavailable(p.Status))
	if parent != nil {
		fmt.Printf("Parent: %s (PID %d)\n", unavailable(parent.Name), parent.PID)
	} else {
		fmt.Println("Parent: unavailable")
	}
	fmt.Printf("Children: %d\n", len(children))
	for _, child := range children {
		fmt.Printf("  %d  %s\n", child.PID, unavailable(child.Name))
	}
	if p.Warning != "" {
		fmt.Printf("Warning: %s\n", p.Warning)
	}
	return 0
}

func connectionsCommand(args []string) int {
	fs := flag.NewFlagSet("connections", flag.ContinueOnError)
	pidValue := fs.Int("pid", 0, "Filter by process PID")
	format := fs.String("format", "text", "Output format: text or json")
	fs.SetOutput(os.Stdout)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *pidValue < 0 {
		fmt.Fprintln(os.Stderr, "PID must be a positive integer")
		return 2
	}
	items, err := network.List()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *pidValue != 0 {
		items = network.FilterByPID(items, int32(*pidValue))
	}
	if *format == "json" {
		return returnOutput(map[string]any{"connections": items, "warning": network.PermissionHint()})
	}
	fmt.Printf("%-5s %-5s %-32s %-32s %-12s %s\n", "PROTO", "PID", "LOCAL", "REMOTE", "STATE", "PROCESS")
	for _, c := range items {
		local := fmt.Sprintf("%s:%d", c.LocalIP, c.LocalPort)
		remote := "-"
		if c.RemoteIP != "" || c.RemotePort != 0 {
			remote = fmt.Sprintf("%s:%d", c.RemoteIP, c.RemotePort)
		}
		fmt.Printf("%-5s %-5d %-32s %-32s %-12s %s\n", c.Protocol, c.PID, local, remote, c.State, c.ProcessName)
	}
	fmt.Printf("Note: %s\n", network.PermissionHint())
	return 0
}

func hashCommand(args []string) int {
	fs := flag.NewFlagSet("hash", flag.ContinueOnError)
	filePath := fs.String("file", "", "File path")
	format := fs.String("format", "text", "Output format: text or json")
	fs.SetOutput(os.Stdout)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	path := *filePath
	if path == "" && fs.NArg() == 1 {
		path = fs.Arg(0)
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, "Usage: procmosaic hash --file <path>")
		return 2
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}
	meta, err := integrity.InspectFile(absolute)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Hash inspection failed: %v\n", err)
		return 1
	}
	if *format == "json" {
		return returnOutput(meta)
	}
	fmt.Printf("Path: %s\nSHA-256: %s\nSize: %d bytes\nModified: %s\nMode: %s\n",
		meta.Path, meta.SHA256, meta.Size, meta.ModifiedTime, meta.Mode)
	return 0
}

func snapshotCommand(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: procmosaic snapshot create [--output path]")
		fmt.Fprintln(os.Stderr, "       procmosaic snapshot diff before.json after.json [--format json]")
		return 2
	}
	switch args[0] {
	case "create":
		return snapshotCreate(args[1:])
	case "diff":
		return snapshotDiff(args[1:])
	case "-h", "--help", "help":
		fmt.Print("Usage:\n  procmosaic snapshot create [--output path]\n  procmosaic snapshot diff before.json after.json [--format json]\n")
		return 0
	default:
		fmt.Fprintf(os.Stderr, "Unknown snapshot subcommand: %s\n", args[0])
		return 2
	}
}

func snapshotCreate(args []string) int {
	fs := flag.NewFlagSet("snapshot create", flag.ContinueOnError)
	outputPath := fs.String("output", "", "Snapshot output path")
	format := fs.String("format", "text", "Confirmation format: text or json")
	fs.SetOutput(os.Stdout)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	provider := processpkg.NewProvider()
	processes, err := provider.List()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Snapshot process collection failed: %v\n", err)
		return 1
	}
	connections, connErr := network.List()
	warnings := make([]string, 0)
	if connErr != nil {
		warnings = append(warnings, connErr.Error())
		connections = []model.Connection{}
	} else {
		warnings = append(warnings, network.PermissionHint())
	}
	path := *outputPath
	if path == "" {
		path = "procmosaic-" + snapshotTimestamp() + ".json"
	}
	if err := snapshot.Create(path, processes, connections, warnings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	absolute, _ := filepath.Abs(path)
	if *format == "json" {
		return returnOutput(map[string]any{"output": absolute, "processes": len(processes), "network_connections": len(connections)})
	}
	fmt.Printf("Snapshot created: %s\nProcesses: %d\nNetwork connections: %d\n", absolute, len(processes), len(connections))
	return 0
}

func snapshotTimestamp() string {
	return time.Now().UTC().Format("20060102-150405Z")
}

func snapshotDiff(args []string) int {
	formatValue := "text"
	positional := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "--format" && i+1 < len(args) {
			formatValue = args[i+1]
			i++
			continue
		}
		if strings.HasPrefix(args[i], "--format=") {
			formatValue = strings.TrimPrefix(args[i], "--format=")
			continue
		}
		positional = append(positional, args[i])
	}
	fs := flag.NewFlagSet("snapshot diff", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)
	if err := fs.Parse(positional); err != nil {
		return 2
	}
	if fs.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "Usage: procmosaic snapshot diff before.json after.json [--format json]")
		return 2
	}
	before, err := snapshot.Load(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot load before snapshot: %v\n", err)
		return 1
	}
	after, err := snapshot.Load(fs.Arg(1))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot load after snapshot: %v\n", err)
		return 1
	}
	diff := analysis.Compare(before, after)
	diff.BeforeFile = fs.Arg(0)
	diff.AfterFile = fs.Arg(1)
	if formatValue == "json" {
		return returnOutput(diff)
	}
	fmt.Printf("Snapshot diff: %s -> %s\n", fs.Arg(0), fs.Arg(1))
	for _, change := range diff.Processes {
		switch change.Type {
		case "new":
			fmt.Printf("[NEW PROCESS] PID %d  %s  %s\n", change.PID, change.After.Name, change.After.Executable)
		case "terminated":
			fmt.Printf("[TERMINATED] PID %d  %s  %s\n", change.PID, change.Before.Name, change.Before.Executable)
		case "executable_changed":
			fmt.Printf("[EXECUTABLE CHANGED] PID %d  %s -> %s\n", change.PID, change.Before.Executable, change.After.Executable)
		case "parent_changed":
			fmt.Printf("[PARENT CHANGED] PID %d  PPID %d -> %d\n", change.PID, change.Before.PPID, change.After.PPID)
		}
	}
	for _, change := range diff.Connections {
		c := change.After
		if change.Before != nil {
			c = change.Before
		}
		fmt.Printf("[CONNECTION %s] %s %s:%d -> %s:%d PID=%d\n",
			strings.ToUpper(change.Type), c.Protocol, c.LocalIP, c.LocalPort, c.RemoteIP, c.RemotePort, c.PID)
	}
	if len(diff.Processes) == 0 && len(diff.Connections) == 0 {
		fmt.Println("No process or network connection changes detected.")
	}
	return 0
}

func returnOutput(value any) int {
	if err := output.Write("json", value); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	return 0
}

func unavailable(value string) string {
	if value == "" {
		return "<unavailable>"
	}
	return value
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max-3] + "..."
}
