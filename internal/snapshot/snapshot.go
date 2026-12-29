package snapshot

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"

	"github.com/selimstone/procmosaic/internal/model"
)

const SchemaVersion = 1

type Snapshot struct {
	SchemaVersion   int                 `json:"schema_version"`
	CreatedAt       string              `json:"created_at"`
	OperatingSystem string              `json:"operating_system"`
	Processes       []model.Process     `json:"processes"`
	Connections     []model.Connection  `json:"network_connections"`
	Warnings        []string            `json:"warnings,omitempty"`
}

func New(processes []model.Process, connections []model.Connection, warnings []string) Snapshot {
	return Snapshot{
		SchemaVersion:   SchemaVersion,
		CreatedAt:       time.Now().UTC().Format(time.RFC3339Nano),
		OperatingSystem: runtime.GOOS,
		Processes:       processes,
		Connections:     connections,
		Warnings:        warnings,
	}
}

// Create writes a new snapshot without replacing an existing file. Snapshot
// output may contain local process and network metadata, so it is created with
// owner-only permissions where the operating system supports them.
func Create(path string, processes []model.Process, connections []model.Connection, warnings []string) error {
	current := New(processes, connections, warnings)
	data, err := json.MarshalIndent(current, "", "  ")
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	data = append(data, '\n')

	if path == "" {
		path = "procmosaic-" + time.Now().UTC().Format("20060102-150405.000000000Z") + ".json"
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("create snapshot %q: %w", path, err)
	}

	n, writeErr := file.Write(data)
	if writeErr == nil && n != len(data) {
		writeErr = io.ErrShortWrite
	}
	if writeErr != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return fmt.Errorf("write snapshot %q: %w", path, writeErr)
	}

	if err := file.Sync(); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return fmt.Errorf("sync snapshot %q: %w", path, err)
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return fmt.Errorf("close snapshot %q: %w", path, err)
	}

	return nil
}

func Load(path string) (Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Snapshot{}, err
	}

	var current Snapshot
	if err := json.Unmarshal(data, &current); err != nil {
		return Snapshot{}, fmt.Errorf("invalid snapshot %q: %w", path, err)
	}
	if current.SchemaVersion != SchemaVersion {
		return Snapshot{}, fmt.Errorf(
			"unsupported snapshot schema version %d (expected %d)",
			current.SchemaVersion, SchemaVersion,
		)
	}

	return current, nil
}
