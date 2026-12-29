package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/selimstone/procmosaic/internal/collector"
	"github.com/selimstone/procmosaic/internal/model"
	"github.com/selimstone/procmosaic/internal/process"
)

type testCollectorClient struct {
	processes     []model.Process
	process       model.Process
	connections   []model.Connection
	listErr       error
	inspectErr    error
	connectionErr error
	connectionPID int32
}

func (c *testCollectorClient) ListProcesses(context.Context) ([]model.Process, error) {
	return c.processes, c.listErr
}

func (c *testCollectorClient) InspectProcess(context.Context, int32) (model.Process, error) {
	return c.process, c.inspectErr
}

func (c *testCollectorClient) ListConnections(_ context.Context, pid int32) ([]model.Connection, error) {
	c.connectionPID = pid
	return c.connections, c.connectionErr
}

type testProcessProvider struct {
	processes    []model.Process
	process      model.Process
	listErr      error
	inspectErr   error
	listCalls    int
	inspectCalls int
}

func (p *testProcessProvider) List() ([]model.Process, error) {
	p.listCalls++
	return p.processes, p.listErr
}

func (p *testProcessProvider) Inspect(int32) (model.Process, error) {
	p.inspectCalls++
	return p.process, p.inspectErr
}

var _ process.Provider = (*testProcessProvider)(nil)

func TestCollectorFallbackOnlyWhenUnavailable(t *testing.T) {
	fallback := &testProcessProvider{processes: []model.Process{{PID: 7}}}
	client := &testCollectorClient{listErr: collector.ErrUnavailable}

	got, err := listProcessesWithFallback(client, fallback)
	if err != nil || len(got) != 1 || got[0].PID != 7 || fallback.listCalls != 1 {
		t.Fatalf("listProcessesWithFallback() = %+v, %v; fallback calls = %d", got, err, fallback.listCalls)
	}

	backendErr := errors.New("collector response invalid")
	fallback.listCalls = 0
	client.listErr = backendErr
	_, err = listProcessesWithFallback(client, fallback)
	if !errors.Is(err, backendErr) || fallback.listCalls != 0 {
		t.Fatalf("non-availability error = %v; fallback calls = %d", err, fallback.listCalls)
	}
}

func TestCollectorInspectFallbackOnlyWhenUnavailable(t *testing.T) {
	fallback := &testProcessProvider{process: model.Process{PID: 7}}
	client := &testCollectorClient{inspectErr: collector.ErrUnavailable}

	got, err := inspectProcessWithFallback(client, fallback, 7)
	if err != nil || got.PID != 7 || fallback.inspectCalls != 1 {
		t.Fatalf("inspectProcessWithFallback() = %+v, %v; fallback calls = %d", got, err, fallback.inspectCalls)
	}

	backendErr := errors.New("collector response invalid")
	fallback.inspectCalls = 0
	client.inspectErr = backendErr
	_, err = inspectProcessWithFallback(client, fallback, 7)
	if !errors.Is(err, backendErr) || fallback.inspectCalls != 0 {
		t.Fatalf("non-availability error = %v; fallback calls = %d", err, fallback.inspectCalls)
	}
}

func TestCollectorConnectionFallbackFiltersPID(t *testing.T) {
	fallbackCalls := 0
	fallback := func() ([]model.Connection, error) {
		fallbackCalls++
		return []model.Connection{{PID: 7}, {PID: 8}}, nil
	}
	client := &testCollectorClient{connectionErr: collector.ErrUnavailable}

	got, err := listConnectionsWithFallback(client, 8, fallback)
	if err != nil || len(got) != 1 || got[0].PID != 8 || fallbackCalls != 1 {
		t.Fatalf("listConnectionsWithFallback() = %+v, %v; fallback calls = %d", got, err, fallbackCalls)
	}

	client.connections = []model.Connection{{PID: 9}}
	client.connectionErr = nil
	got, err = listConnectionsWithFallback(client, 8, fallback)
	if err != nil || len(got) != 1 || got[0].PID != 9 || fallbackCalls != 1 {
		t.Fatalf("Collector connections = %+v, %v; fallback calls = %d", got, err, fallbackCalls)
	}
}

func TestParseSnapshotDiffArgs(t *testing.T) {
	before, after, format, help, err := parseSnapshotDiffArgs([]string{
		"before.json", "after.json", "--format", "json",
	})
	if err != nil || help {
		t.Fatalf("unexpected parse result: help=%v err=%v", help, err)
	}
	if before != "before.json" || after != "after.json" || format != "json" {
		t.Fatalf("unexpected parsed arguments: %q %q %q", before, after, format)
	}
}

func TestParseSnapshotDiffArgsSupportsFormatBeforePaths(t *testing.T) {
	before, after, format, help, err := parseSnapshotDiffArgs([]string{
		"--format=json", "before.json", "after.json",
	})
	if err != nil || help {
		t.Fatalf("unexpected parse result: help=%v err=%v", help, err)
	}
	if before != "before.json" || after != "after.json" || format != "json" {
		t.Fatalf("unexpected parsed arguments: %q %q %q", before, after, format)
	}
}

func TestParseSnapshotDiffArgsRejectsInvalidFormatAndFlags(t *testing.T) {
	_, _, _, _, err := parseSnapshotDiffArgs([]string{"before.json", "after.json", "--format", "xml"})
	if err == nil {
		t.Fatal("expected invalid output format to be rejected")
	}

	_, _, _, _, err = parseSnapshotDiffArgs([]string{"before.json", "after.json", "--unknown"})
	if err == nil {
		t.Fatal("expected unknown flag to be rejected")
	}
}

func TestParseSnapshotDiffArgsRecognizesHelp(t *testing.T) {
	_, _, _, help, err := parseSnapshotDiffArgs([]string{"--help"})
	if err != nil || !help {
		t.Fatalf("expected help response, got help=%v err=%v", help, err)
	}
}

func TestSafeTextEscapesTerminalControlCharacters(t *testing.T) {
	got := safeText("hello\x1b[31m\nworld")
	want := "hello\\u001b[31m\\u000aworld"
	if got != want {
		t.Fatalf("safeText() = %q, want %q", got, want)
	}
}

func TestTruncatePreservesUTF8(t *testing.T) {
	got := truncate("ağcdef", 5)
	if got != "ağ..." {
		t.Fatalf("truncate() = %q, want %q", got, "ağ...")
	}
}

func TestProcessesRejectsUnsupportedOutputFormat(t *testing.T) {
	if code := Run([]string{"processes", "--format", "xml"}); code != 2 {
		t.Fatalf("Run() returned %d, want exit code 2 for unsupported output format", code)
	}
}

func TestValidateFormat(t *testing.T) {
	for _, format := range []string{"text", "json", "TEXT", "JSON"} {
		if err := validateFormat(format); err != nil {
			t.Errorf("validateFormat(%q) returned unexpected error: %v", format, err)
		}
	}
	if err := validateFormat("xml"); err == nil {
		t.Fatal("validateFormat should reject unsupported formats")
	}
}

func captureStdout(t *testing.T, run func()) string {
	t.Helper()

	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("create stdout pipe: %v", err)
	}
	os.Stdout = writer

	run()

	if err := writer.Close(); err != nil {
		os.Stdout = original
		_ = reader.Close()
		t.Fatalf("close stdout writer: %v", err)
	}
	os.Stdout = original

	output, err := io.ReadAll(reader)
	_ = reader.Close()
	if err != nil {
		t.Fatalf("read captured stdout: %v", err)
	}
	return string(output)
}

func TestRunTopLevelHelpShowsBanner(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "no arguments"},
		{name: "long help", args: []string{"--help"}},
		{name: "short help", args: []string{"-h"}},
		{name: "help command", args: []string{"help"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var exitCode int
			got := captureStdout(t, func() {
				exitCode = Run(test.args)
			})
			if exitCode != 0 {
				t.Fatalf("Run() = %d, want 0", exitCode)
			}
			if !strings.Contains(got, " ___ ___  ___  __  __  ___  ___") {
				t.Fatalf("top-level help is missing the ProcMosaic ASCII banner:\n%s", got)
			}
			if !strings.Contains(got, "USAGE") || !strings.Contains(got, "COMMANDS") || !strings.Contains(got, "EXAMPLES") {
				t.Fatalf("top-level help is missing a help section:\n%s", got)
			}
		})
	}
}

func TestCommandHelpDoesNotShowBanner(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "processes", args: []string{"processes", "--help"}},
		{name: "tree", args: []string{"tree", "--help"}},
		{name: "inspect", args: []string{"inspect", "--help"}},
		{name: "connections", args: []string{"connections", "--help"}},
		{name: "hash", args: []string{"hash", "--help"}},
		{name: "snapshot", args: []string{"snapshot", "--help"}},
		{name: "snapshot diff", args: []string{"snapshot", "diff", "--help"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var exitCode int
			got := captureStdout(t, func() {
				exitCode = Run(test.args)
			})
			if exitCode != 0 {
				t.Fatalf("Run() = %d, want 0", exitCode)
			}
			if strings.Contains(got, " ___ ___  ___  __  __  ___  ___") {
				t.Fatalf("command-specific help unexpectedly contains the global banner:\n%s", got)
			}
			if !strings.Contains(got, "DESCRIPTION") || !strings.Contains(got, "EXAMPLES") {
				t.Fatalf("command-specific help is missing descriptive sections:\n%s", got)
			}
		})
	}
}

func TestVersionDoesNotShowBanner(t *testing.T) {
	var exitCode int
	got := captureStdout(t, func() {
		exitCode = Run([]string{"version"})
	})
	if exitCode != 0 {
		t.Fatalf("Run(version) = %d, want 0", exitCode)
	}
	if strings.Contains(got, " ___ ___  ___  __  __  ___  ___") {
		t.Fatalf("version output unexpectedly contains the banner:\n%s", got)
	}
	if got != "procmosaic 0.3.0-dev\n" {
		t.Fatalf("unexpected version output: %q", got)
	}
}

func TestProcessesHelpExplainsFormatOption(t *testing.T) {
	var exitCode int
	got := captureStdout(t, func() {
		exitCode = Run([]string{"processes", "--help"})
	})
	if exitCode != 0 {
		t.Fatalf("Run(processes --help) = %d, want 0", exitCode)
	}
	for _, expected := range []string{"List running processes", "--format text|json", "procmosaic processes --format json"} {
		if !strings.Contains(got, expected) {
			t.Errorf("processes help is missing %q:\n%s", expected, got)
		}
	}
}
