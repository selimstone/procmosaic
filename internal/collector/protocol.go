package collector

import "fmt"

// ProtocolVersion is incremented when the local CLI/Collector wire contract
// changes incompatibly.
const ProtocolVersion = 1

type Operation string

const (
	OperationStatus          Operation = "status"
	OperationListProcesses   Operation = "processes.list"
	OperationInspectProcess  Operation = "process.inspect"
	OperationListConnections Operation = "connections.list"
)

// Request is a read-only query sent from the CLI to the local Collector.
type Request struct {
	Version   int       `json:"version"`
	RequestID string    `json:"request_id"`
	Operation Operation `json:"operation"`
	PID       int32     `json:"pid,omitempty"`
}

func (r Request) Validate() error {
	if r.Version != ProtocolVersion {
		return fmt.Errorf("unsupported collector protocol version %d", r.Version)
	}
	if r.RequestID == "" {
		return fmt.Errorf("request_id is required")
	}

	switch r.Operation {
	case OperationStatus, OperationListProcesses, OperationListConnections:
		if r.PID < 0 {
			return fmt.Errorf("pid cannot be negative")
		}
	case OperationInspectProcess:
		if r.PID <= 0 {
			return fmt.Errorf("process.inspect requires a positive PID")
		}
	default:
		return fmt.Errorf("unsupported collector operation %q", r.Operation)
	}
	return nil
}

// Response is returned for every valid request. Data contains operation data
// encoded as JSON; Coverage explains how complete the collection was.
type Response struct {
	Version   int            `json:"version"`
	RequestID string         `json:"request_id"`
	Success   bool           `json:"success"`
	Data      []byte         `json:"data,omitempty"`
	Error     *ProtocolError `json:"error,omitempty"`
	Coverage  Coverage       `json:"coverage"`
}

type ProtocolError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Coverage struct {
	Collector   CollectorInfo    `json:"collector"`
	Processes   ResourceCoverage `json:"processes"`
	Connections ResourceCoverage `json:"connections"`
}

type CollectorInfo struct {
	Available      bool   `json:"available"`
	Platform       string `json:"platform"`
	Version        string `json:"version"`
	PrivilegeLevel string `json:"privilege_level"`
}

type ResourceCoverage struct {
	Discovered   int           `json:"discovered"`
	Returned     int           `json:"returned"`
	Partial      int           `json:"partial"`
	Unavailable  int           `json:"unavailable"`
	Restrictions []Restriction `json:"restrictions,omitempty"`
}

type Restriction struct {
	Resource string `json:"resource"`
	PID      int32  `json:"pid,omitempty"`
	Code     string `json:"code"`
	Source   string `json:"source,omitempty"`
	Message  string `json:"message"`
}
