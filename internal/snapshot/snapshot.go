package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/selimstone/procmosaic/internal/model"
)

const SchemaVersion = 1

type Snapshot struct {
	SchemaVersion   int                `json:"schema_version"`
	CreatedAt       string             `json:"created_at"`
	OperatingSystem string             `json:"operating_system"`
	Processes       []model.Process    `json:"processes"`
	Connections     []model.Connection `json:"network_connections"`
	Warnings        []string           `json:"warnings,omitempty"`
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

func Create(path string, processes []model.Process, connections []model.Connection, warnings []string) error {
	s := New(processes, connections, warnings)
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if path == "" {
		path = "procmosaic-" + time.Now().UTC().Format("20060102-150405Z") + ".json"
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("write snapshot: %w", err)
	}
	return nil
}

func Load(path string) (Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Snapshot{}, err
	}
	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return Snapshot{}, fmt.Errorf("invalid snapshot %q: %w", path, err)
	}
	if s.SchemaVersion != SchemaVersion {
		return Snapshot{}, fmt.Errorf("unsupported snapshot schema version %d (expected %d)", s.SchemaVersion, SchemaVersion)
	}
	return s, nil
}
