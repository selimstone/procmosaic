package cli

import "testing"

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
