package collector

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ProtocolVersion is incremented when the local CLI/Collector wire contract
// changes incompatibly.
const ProtocolVersion = 2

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
	if strings.TrimSpace(r.RequestID) == "" {
		return fmt.Errorf("request_id is required")
	}

	switch r.Operation {
	case OperationStatus, OperationListProcesses:
		if r.PID != 0 {
			return fmt.Errorf("%s does not accept a PID filter", r.Operation)
		}
	case OperationListConnections:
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

// Response is returned for every valid request. Data is a raw JSON value.
type Response struct {
	Version   int             `json:"version"`
	RequestID string          `json:"request_id"`
	Success   bool            `json:"success"`
	Data      json.RawMessage `json:"data,omitempty"`
	Error     *ProtocolError  `json:"error,omitempty"`
}

func (r Response) Validate() error {
	if r.Version != ProtocolVersion {
		return fmt.Errorf("unsupported collector protocol version %d", r.Version)
	}
	if strings.TrimSpace(r.RequestID) == "" {
		return fmt.Errorf("request_id is required")
	}
	if r.Success && r.Error != nil {
		return fmt.Errorf("successful response cannot contain an error")
	}
	if !r.Success && r.Error == nil {
		return fmt.Errorf("failed response must contain an error")
	}
	if !r.Success && len(r.Data) != 0 {
		return fmt.Errorf("failed response cannot contain data")
	}
	if len(r.Data) > 0 && !json.Valid(r.Data) {
		return fmt.Errorf("response data must be valid JSON")
	}
	return nil
}

type ProtocolError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
