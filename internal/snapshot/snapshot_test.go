package snapshot

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/selimstone/procmosaic/internal/model"
)

func TestSnapshotCreateAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "snapshot.json")
	processes := []model.Process{{PID: 42, PPID: 1, Name: "test", StartTime: "2026-01-01T00:00:00Z"}}
	connections := []model.Connection{{Protocol: "tcp", LocalPort: 443, PID: 42}}

	if err := Create(path, processes, connections, nil); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		t.Fatalf("snapshot path: info=%v err=%v", info, err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.SchemaVersion != SchemaVersion || len(loaded.Processes) != 1 || len(loaded.Connections) != 1 {
		t.Fatalf("unexpected snapshot: %#v", loaded)
	}
	if loaded.OperatingSystem == "" || loaded.CreatedAt == "" {
		t.Fatalf("snapshot metadata is incomplete: %#v", loaded)
	}
}

func TestSnapshotRejectsUnsupportedSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte(`{"schema_version":999}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("expected unsupported schema error")
	}
}

func TestSnapshotDoesNotOverwriteExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.json")
	original := []byte("keep this snapshot")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}

	if err := Create(path, nil, nil, nil); err == nil {
		t.Fatal("expected existing snapshot path to be rejected")
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(original) {
		t.Fatalf("existing snapshot was modified: %q", got)
	}
}
