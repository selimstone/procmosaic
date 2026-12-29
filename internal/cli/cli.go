package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/selimstone/procmosaic/internal/analysis"
	collectorpkg "github.com/selimstone/procmosaic/internal/collector"
	"github.com/selimstone/procmosaic/internal/integrity"
	"github.com/selimstone/procmosaic/internal/model"
	"github.com/selimstone/procmosaic/internal/network"
	"github.com/selimstone/procmosaic/internal/output"
	processpkg "github.com/selimstone/procmosaic/internal/process"
	"github.com/selimstone/procmosaic/internal/snapshot"
)

var version = "0.3.0-dev"

type collectorClient interface {
	ListProcesses(context.Context) ([]model.Process, error)
	InspectProcess(context.Context, int32) (model.Process, error)
	ListConnections(context.Context, int32) ([]model.Connection, error)
}

func listProcesses() ([]model.Process, error) {
	return listProcessesWithFallback(collectorpkg.NewLocalClient(), processpkg.NewProvider())
}

func listProcessesWithFallback(client collectorClient, fallback processpkg.Provider) ([]model.Process, error) {
	items, err := client.ListProcesses(context.Background())
	if errors.Is(err, collectorpkg.ErrUnavailable) {
		return fallback.List()
	}
	return items, err
}

func inspectProcess(pid int32) (model.Process, error) {
	return inspectProcessWithFallback(collectorpkg.NewLocalClient(), processpkg.NewProvider(), pid)
}

func inspectProcessWithFallback(client collectorClient, fallback processpkg.Provider, pid int32) (model.Process, error) {
	item, err := client.InspectProcess(context.Background(), pid)
	if errors.Is(err, collectorpkg.ErrUnavailable) {
		return fallback.Inspect(pid)
	}
	return item, err
}

func listConnections(pid int32) ([]model.Connection, error) {
	return listConnectionsWithFallback(collectorpkg.NewLocalClient(), pid, network.List)
}

func listConnectionsWithFallback(client collectorClient, pid int32, fallback func() ([]model.Connection, error)) ([]model.Connection, error) {
	items, err := client.ListConnections(context.Background(), pid)
	if !errors.Is(err, collectorpkg.ErrUnavailable) {
		return items, err
	}
	items, err = fallback()
	if err != nil {
		return nil, err
	}
	if pid > 0 {
		items = network.FilterByPID(items, pid)
	}
	return items, nil
}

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
		fmt.Fprintf(os.Stderr, "Unknown command: %s\nRun 'procmosaic --help' for usage.\n", safeText(args[0]))
		return 2
	}
}

func printHelp() {
	fmt.Print(`
 ___ ___  ___  __  __  ___  ___   _   ___ ___
| _ \ _ \/ _ \|  \/  |/ _ \/ __| /_\ |_ _/ __|
|  _/   / (_) | |\/| | (_) \__ \/ _ \ | | (__
|_| |_|_\\___/|_|  |_|\___/|___/_/ \_\___\___|

   Process & Network Inspector

USAGE
  procmosaic <command> [flags]

COMMANDS
  processes       List processes
  tree            Show process hierarchy
  inspect         Inspect a process
  connections     List network connections
  hash            Calculate file SHA-256
  snapshot        Create or compare snapshots
  version         Show version

EXAMPLES
  procmosaic processes
  procmosaic inspect --pid 1234
  procmosaic snapshot --help

Use "procmosaic <command> --help"
for command-specific help.
`)
}

func parseFlags(fs *flag.FlagSet, args []string, usage string) int {
	fs.SetOutput(os.Stderr)
	fs.Usage = func() {
		fmt.Fprintln(os.Stdout, usage)
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	return -1
}

func validateFormat(format string) error {
	switch strings.ToLower(format) {
	case "text", "json":
		return nil
	default:
		return fmt.Errorf("unsupported output format %q (use text or json)", format)
	}
}

func processesCommand(args []string) int {
	fs := flag.NewFlagSet("processes", flag.ContinueOnError)
	format := fs.String("format", "text", "Output format: text or json")
	usage := "Usage: procmosaic processes [--format text|json]"
	helpText := `Usage: procmosaic processes [--format text|json]

DESCRIPTION
  List running processes. Each row includes the process ID,
  parent process ID, owner, start time, status, name, and executable path.

OPTIONS
  --format text|json   Select human-readable text or machine-readable JSON.
                       Default: text
  -h, --help           Show this help.

EXAMPLES
  procmosaic processes
  procmosaic processes --format json

NOTES
 This command does not modify running processes.
`
	if code := parseFlags(fs, args, helpText); code >= 0 {
		return code
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if err := validateFormat(*format); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	items, err := listProcesses()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Process discovery failed: %v\n", err)
		return 1
	}
	if strings.EqualFold(*format, "json") {
		if err := output.Write("json", items); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		return 0
	}

	fmt.Printf("%-8s %-8s %-16s %-20s %-12s %-24s %s\n",
		"PID", "PPID", "USER", "START TIME", "STATUS", "NAME", "EXECUTABLE")
	for _, item := range items {
		fmt.Printf("%-8d %-8d %-16s %-20s %-12s %-24s %s\n",
			item.PID,
			item.PPID,
			truncate(safeText(item.Username), 16),
			truncate(safeText(item.StartTime), 20),
			truncate(safeText(item.Status), 12),
			truncate(safeText(item.Name), 24),
			item.Executable,
		)
		if item.Warning != "" {
			fmt.Printf("  warning: %s\n", item.Warning)
		}
	}
	return 0
}

func treeCommand(args []string) int {
	fs := flag.NewFlagSet("tree", flag.ContinueOnError)
	format := fs.String("format", "text", "Output format: text or json")
	pidValue := fs.Int("pid", 0, "Root process PID")
	usage := "Usage: procmosaic tree [--pid PID] [--format text|json]"
	helpText := `Usage: procmosaic tree [--pid PID] [--format text|json]

DESCRIPTION
  Display parent-child relationships as a process tree. Without --pid, the
  command shows all discovered process trees. With --pid, it shows only the
  selected process and its descendants.

OPTIONS
  --pid PID            Show the subtree rooted at this process ID.
                       Default: all discovered processes
  --format text|json   Select text or JSON output. Default: text
  -h, --help           Show this help.

EXAMPLES
  procmosaic tree
  procmosaic tree --pid 1234
  procmosaic tree --pid 1234 --format json

NOTES
  Processes whose parent is unavailable may appear as separate roots.
`
	if code := parseFlags(fs, args, helpText); code >= 0 {
		return code
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if err := validateFormat(*format); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	items, err := listProcesses()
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

	if strings.EqualFold(*format, "json") {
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
		renderTree(root, "", true, true)
	}
	return 0
}

func renderTree(node *processpkg.TreeNode, prefix string, last, root bool) {
	name := node.Process.Name
	if name == "" {
		name = "<unavailable>"
	} else {
		name = safeText(name)
	}

	if root {
		fmt.Printf("%s (PID %d, PPID %d)", name, node.Process.PID, node.Process.PPID)
	} else {
		branch := "├── "
		if last {
			branch = "└── "
		}
		fmt.Printf("%s%s%s (PID %d, PPID %d)", prefix, branch, name, node.Process.PID, node.Process.PPID)
	}
	if node.Detached {
		fmt.Print(" [detached cycle component]")
	}
	fmt.Println()

	childPrefix := prefix
	if !root {
		if last {
			childPrefix += "    "
		} else {
			childPrefix += "│   "
		}
	}
	for i, child := range node.Children {
		renderTree(child, childPrefix, i == len(node.Children)-1, false)
	}
}

func inspectCommand(args []string) int {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	pidValue := fs.Int("pid", 0, "Process PID")
	format := fs.String("format", "text", "Output format: text or json")
	usage := "Usage: procmosaic inspect --pid PID [--format text|json]"
	helpText := `Usage: procmosaic inspect --pid PID [--format text|json]

DESCRIPTION
  Inspect one process and report its identity, executable, owner, start time,
  status, parent process, and child processes.

OPTIONS
  --pid PID            Process ID to inspect. Required.
  --format text|json   Select text or JSON output. Default: text
  -h, --help           Show this help.

EXAMPLES
  procmosaic inspect --pid 1234
  procmosaic inspect --pid 1234 --format json

NOTES
  This command does not modify the inspected process.
`
	if code := parseFlags(fs, args, helpText); code >= 0 {
		return code
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if err := validateFormat(*format); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if err := processpkg.ValidatePID(*pidValue); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	item, err := inspectProcess(int32(*pidValue))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Process inspection failed: %v\n", err)
		return 1
	}

	items, listErr := listProcesses()
	var parent *model.Process
	children := make([]model.Process, 0)
	for _, candidate := range items {
		if candidate.PID == item.PPID {
			current := candidate
			parent = &current
		}
		if candidate.PPID == item.PID {
			children = append(children, candidate)
		}
	}

	report := map[string]any{
		"process":  item,
		"parent":   parent,
		"children": children,
	}
	if listErr != nil {
		report["relationships_warning"] = listErr.Error()
	}
	if strings.EqualFold(*format, "json") {
		return returnOutput(report)
	}

	fmt.Printf("PID: %d\nPPID: %d\nName: %s\nExecutable: %s\nUsername: %s\nStart time: %s\nStatus: %s\n",
		item.PID, item.PPID, unavailable(item.Name), unavailable(item.Executable),
		unavailable(item.Username), unavailable(item.StartTime), unavailable(item.Status))
	if parent != nil {
		fmt.Printf("Parent: %s (PID %d)\n", unavailable(parent.Name), parent.PID)
	} else {
		fmt.Println("Parent: unavailable")
	}
	fmt.Printf("Children: %d\n", len(children))
	for _, child := range children {
		fmt.Printf("  %d  %s\n", child.PID, unavailable(child.Name))
	}
	if item.Warning != "" {
		fmt.Printf("Warning: %s\n", safeText(item.Warning))
	}
	if listErr != nil {
		fmt.Printf("Relationships warning: %s\n", safeText(listErr.Error()))
	}
	return 0
}

func connectionsCommand(args []string) int {
	fs := flag.NewFlagSet("connections", flag.ContinueOnError)
	pidValue := fs.Int("pid", 0, "Filter by process PID")
	format := fs.String("format", "text", "Output format: text or json")
	usage := "Usage: procmosaic connections [--pid PID] [--format text|json]"
	helpText := `Usage: procmosaic connections [--pid PID] [--format text|json]

DESCRIPTION
  List local TCP and UDP sockets, including local and remote endpoints,
  connection state, and the process associated with each socket when available.

OPTIONS
  --pid PID            Show connections associated with this process ID only.
                       Omit this option to list all discovered connections.
  --format text|json   Select text or JSON output. Default: text
  -h, --help           Show this help.

EXAMPLES
  procmosaic connections
  procmosaic connections --pid 1234
  procmosaic connections --format json

NOTES
  This command does not modify network connections.
`
	if code := parseFlags(fs, args, helpText); code >= 0 {
		return code
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if err := validateFormat(*format); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if *pidValue < 0 {
		fmt.Fprintln(os.Stderr, "PID must not be negative; omit --pid to list all connections")
		return 2
	}

	items, err := listConnections(int32(*pidValue))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if strings.EqualFold(*format, "json") {
		return returnOutput(map[string]any{"connections": items})
	}

	fmt.Printf("%-5s %-7s %-32s %-32s %-12s %s\n",
		"PROTO", "PID", "LOCAL", "REMOTE", "STATE", "PROCESS")
	for _, item := range items {
		local := fmt.Sprintf("%s:%d", safeText(item.LocalIP), item.LocalPort)
		remote := "-"
		if item.RemoteIP != "" || item.RemotePort != 0 {
			remote = fmt.Sprintf("%s:%d", safeText(item.RemoteIP), item.RemotePort)
		}
		fmt.Printf("%-5s %-7d %-32s %-32s %-12s %s\n",
			safeText(item.Protocol), item.PID, local, remote, safeText(item.State), safeText(item.ProcessName))
	}
	return 0
}

func hashCommand(args []string) int {
	fs := flag.NewFlagSet("hash", flag.ContinueOnError)
	filePath := fs.String("file", "", "File path")
	format := fs.String("format", "text", "Output format: text or json")
	usage := "Usage: procmosaic hash --file PATH [--format text|json]"
	helpText := `Usage: procmosaic hash --file PATH [--format text|json]
       procmosaic hash PATH [--format text|json]

DESCRIPTION
  Calculate the SHA-256 digest of a regular file and display its path, size,
  modification time, and file mode.

OPTIONS
  --file PATH          File to inspect. A positional PATH may be used instead.
  --format text|json   Select text or JSON output. Default: text
  -h, --help           Show this help.

EXAMPLES
  procmosaic hash --file ./README.md
  procmosaic hash ./README.md --format json

NOTES
  The command reads the file and checks that it did not change while hashing.
  It does not modify the target file.
`
	if code := parseFlags(fs, args, helpText); code >= 0 {
		return code
	}
	if err := validateFormat(*format); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	path := *filePath
	if path == "" && fs.NArg() == 1 {
		path = fs.Arg(0)
	} else if fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if path == "" {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}

	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}
	metadata, err := integrity.InspectFile(absolute)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Hash inspection failed: %v\n", err)
		return 1
	}
	if strings.EqualFold(*format, "json") {
		return returnOutput(metadata)
	}
	fmt.Printf("Path: %s\nSHA-256: %s\nSize: %d bytes\nModified: %s\nMode: %s\n",
		safeText(metadata.Path), metadata.SHA256, metadata.Size, safeText(metadata.ModifiedTime), safeText(metadata.Mode))
	return 0
}

func snapshotCommand(args []string) int {
	if len(args) == 0 {
		printSnapshotHelp()
		return 2
	}
	switch args[0] {
	case "create":
		return snapshotCreate(args[1:])
	case "diff":
		return snapshotDiff(args[1:])
	case "-h", "--help", "help":
		printSnapshotHelp()
		return 0
	default:
		fmt.Fprintf(os.Stderr, "Unknown snapshot subcommand: %s\n", args[0])
		printSnapshotHelp()
		return 2
	}
}

func printSnapshotHelp() {
	fmt.Print(`Usage: procmosaic snapshot <subcommand> [flags]

DESCRIPTION
  Create a point-in-time system snapshot or compare two saved snapshots.

COMMANDS
  create       Capture processes and network connections into a JSON file.
  diff         Compare two snapshots and report detected changes.

EXAMPLES
  procmosaic snapshot create --output before.json
  procmosaic snapshot diff before.json after.json
  procmosaic snapshot diff --help

Use "procmosaic snapshot <subcommand> --help" for command-specific help.
`)
}

func snapshotCreate(args []string) int {
	fs := flag.NewFlagSet("snapshot create", flag.ContinueOnError)
	outputPath := fs.String("output", "", "Snapshot output path")
	format := fs.String("format", "text", "Confirmation format: text or json")
	usage := "Usage: procmosaic snapshot create [--output PATH] [--format text|json]"
	helpText := `Usage: procmosaic snapshot create [--output PATH] [--format text|json]

DESCRIPTION
  Capture a local snapshot of the processes and network connections visible
  at the time the command runs. The snapshot is stored as a JSON file.

OPTIONS
  --output PATH        Destination file. If omitted, a timestamped filename
                       is created in the current directory.
  --format text|json   Select confirmation text or JSON output. Default: text
  -h, --help           Show this help.

EXAMPLES
  procmosaic snapshot create
  procmosaic snapshot create --output before.json
  procmosaic snapshot create --output before.json --format json

NOTES
  Existing files are never overwritten. Create snapshots at different times
  and compare them with 'procmosaic snapshot diff'.
`
	if code := parseFlags(fs, args, helpText); code >= 0 {
		return code
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(os.Stderr, usage)
		return 2
	}
	if err := validateFormat(*format); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	processes, err := listProcesses()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Snapshot process collection failed: %v\n", err)
		return 1
	}

	connections, err := listConnections(0)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Snapshot connection collection failed: %v\n", err)
		return 1
	}

	path := *outputPath
	if path == "" {
		path = "procmosaic-" + snapshotTimestamp() + ".json"
	}
	if err := snapshot.Create(path, processes, connections, nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}
	if strings.EqualFold(*format, "json") {
		return returnOutput(map[string]any{
			"output": absolute, "processes": len(processes),
			"network_connections": len(connections),
		})
	}
	fmt.Printf("Snapshot created: %s\nProcesses: %d\nNetwork connections: %d\n",
		safeText(absolute), len(processes), len(connections))
	return 0
}

func snapshotDiff(args []string) int {
	beforePath, afterPath, format, help, err := parseSnapshotDiffArgs(args)
	if help {
		fmt.Print(`Usage: procmosaic snapshot diff BEFORE.json AFTER.json [--format text|json]

DESCRIPTION
  Compare two snapshots and report process and network-connection changes,
  including new or terminated processes and changed process identity details.

ARGUMENTS
  BEFORE.json          Earlier snapshot file.
  AFTER.json           Later snapshot file.

OPTIONS
  --format text|json   Select text or JSON output. Default: text
  -h, --help           Show this help.

EXAMPLES
  procmosaic snapshot diff before.json after.json
  procmosaic snapshot diff before.json after.json --format json

NOTES
  Both files must be valid ProcMosaic snapshot files. Snapshot creation itself
  launches a ProcMosaic process, which may appear as a new or terminated entry.
`)
		return 0
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 2
	}

	before, err := snapshot.Load(beforePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot load before snapshot: %v\n", err)
		return 1
	}
	after, err := snapshot.Load(afterPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Cannot load after snapshot: %v\n", err)
		return 1
	}

	diff := analysis.Compare(before, after)
	diff.BeforeFile = beforePath
	diff.AfterFile = afterPath
	if strings.EqualFold(format, "json") {
		return returnOutput(diff)
	}

	fmt.Printf("Snapshot diff: %s -> %s\n", safeText(beforePath), safeText(afterPath))
	for _, change := range diff.Processes {
		switch change.Type {
		case "new":
			fmt.Printf("[NEW PROCESS] PID %d  %s  %s\n",
				change.PID, safeText(change.After.Name), safeText(change.After.Executable))
		case "terminated":
			fmt.Printf("[TERMINATED] PID %d  %s  %s\n",
				change.PID, safeText(change.Before.Name), safeText(change.Before.Executable))
		case "pid_reused":
			fmt.Printf("[PID REUSED] PID %d  %s\n", change.PID, safeText(change.Message))
		case "identity_uncertain":
			fmt.Printf("[IDENTITY UNCERTAIN] PID %d  %s\n", change.PID, safeText(change.Message))
		case "executable_changed":
			fmt.Printf("[EXECUTABLE CHANGED] PID %d  %s -> %s\n",
				change.PID, safeText(change.Before.Executable), safeText(change.After.Executable))
		case "parent_changed":
			fmt.Printf("[PARENT CHANGED] PID %d  PPID %d -> %d\n",
				change.PID, change.Before.PPID, change.After.PPID)
		case "name_changed":
			fmt.Printf("[NAME CHANGED] PID %d  %s -> %s\n",
				change.PID, safeText(change.Before.Name), safeText(change.After.Name))
		default:
			fmt.Printf("[PROCESS %s] PID %d\n", strings.ToUpper(change.Type), change.PID)
		}
	}

	for _, change := range diff.Connections {
		connection := change.After
		if connection == nil {
			connection = change.Before
		}
		if connection == nil {
			continue
		}
		fmt.Printf("[CONNECTION %s] %s %s:%d -> %s:%d PID=%d\n",
			strings.ToUpper(change.Type), safeText(connection.Protocol), safeText(connection.LocalIP),
			connection.LocalPort, safeText(connection.RemoteIP), connection.RemotePort, connection.PID)
	}

	if len(diff.Processes) == 0 && len(diff.Connections) == 0 {
		fmt.Println("No process or network connection changes detected.")
	}
	return 0
}

func parseSnapshotDiffArgs(args []string) (before, after, format string, help bool, err error) {
	format = "text"
	positionals := make([]string, 0, 2)

	for i := 0; i < len(args); i++ {
		argument := args[i]
		switch {
		case argument == "-h" || argument == "--help":
			return "", "", format, true, nil
		case argument == "--format":
			if i+1 >= len(args) {
				return "", "", format, false, fmt.Errorf("--format requires text or json")
			}
			i++
			format = args[i]
		case strings.HasPrefix(argument, "--format="):
			format = strings.TrimPrefix(argument, "--format=")
		case strings.HasPrefix(argument, "-"):
			return "", "", format, false, fmt.Errorf("unknown flag %q", argument)
		default:
			positionals = append(positionals, argument)
		}
	}

	if err := validateFormat(format); err != nil {
		return "", "", format, false, err
	}
	if len(positionals) != 2 {
		return "", "", format, false, fmt.Errorf(
			"usage: procmosaic snapshot diff BEFORE.json AFTER.json [--format text|json]",
		)
	}
	return positionals[0], positionals[1], format, false, nil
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
	return safeText(value)
}

func safeText(value string) string {
	var builder strings.Builder
	for _, char := range value {
		if unicode.IsControl(char) {
			builder.WriteString(fmt.Sprintf("\\u%04x", char))
			continue
		}
		builder.WriteRune(char)
	}
	return builder.String()
}

func truncate(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	if max <= 3 {
		return string(runes[:max])
	}
	return string(runes[:max-3]) + "..."
}

func snapshotTimestamp() string {
	return time.Now().UTC().Format("20060102-150405.000000000Z")
}
