package collector

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/selimstone/procmosaic/internal/model"
	"github.com/selimstone/procmosaic/internal/network"
	"github.com/selimstone/procmosaic/internal/process"
)

const (
	maxRequestBytes   = 64 << 10
	connectionTimeout = 10 * time.Second
)

// Backend supplies the read-only data served by the Collector.
type Backend interface {
	ListProcesses() ([]model.Process, error)
	InspectProcess(pid int32) (model.Process, error)
	ListConnections() ([]model.Connection, error)
}

type providerBackend struct{}

func (providerBackend) ListProcesses() ([]model.Process, error) {
	return process.NewProvider().List()
}

func (providerBackend) InspectProcess(pid int32) (model.Process, error) {
	return process.NewProvider().Inspect(pid)
}

func (providerBackend) ListConnections() ([]model.Connection, error) {
	return network.List()
}

// Server answers Collector protocol requests.
type Server struct {
	backend    Backend
	appVersion string
}

// NewServer returns a Server backed by the existing providers.
func NewServer(appVersion string) *Server {
	return &Server{backend: providerBackend{}, appVersion: appVersion}
}

type statusData struct {
	ProtocolVersion int    `json:"protocol_version"`
	AppVersion      string `json:"app_version"`
}

// Handle validates and executes a single request.
func (s *Server) Handle(req Request) Response {
	if err := req.Validate(); err != nil {
		return failure(req.RequestID, "invalid_request", err)
	}

	var data any
	var err error

	switch req.Operation {
	case OperationStatus:
		data = statusData{ProtocolVersion: ProtocolVersion, AppVersion: s.appVersion}
	case OperationListProcesses:
		data, err = s.backend.ListProcesses()
	case OperationInspectProcess:
		data, err = s.backend.InspectProcess(req.PID)
	case OperationListConnections:
		var connections []model.Connection
		connections, err = s.backend.ListConnections()
		if err == nil && req.PID > 0 {
			connections = network.FilterByPID(connections, req.PID)
		}
		data = connections
	default:
		err = fmt.Errorf("unsupported collector operation %q", req.Operation)
	}
	if err != nil {
		return failure(req.RequestID, "collection_failed", err)
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return failure(req.RequestID, "encoding_failed", err)
	}
	return Response{
		Version:   ProtocolVersion,
		RequestID: req.RequestID,
		Success:   true,
		Data:      raw,
	}
}

// ServeConnection reads one newline-terminated JSON request, writes one JSON
// response and closes the connection. Unreadable requests get no response,
// because they carry no usable request ID.
func (s *Server) ServeConnection(conn io.ReadWriteCloser) error {
	defer conn.Close()

	if d, ok := conn.(interface{ SetDeadline(time.Time) error }); ok {
		err := d.SetDeadline(time.Now().Add(connectionTimeout))
		if err != nil && !errors.Is(err, os.ErrNoDeadline) {
			return fmt.Errorf("set connection deadline: %w", err)
		}
	}

	req, err := readRequest(conn)
	if err != nil {
		return err
	}
	response := s.Handle(req)
	if err := response.Validate(); err != nil {
		return fmt.Errorf("invalid response: %w", err)
	}
	if err := json.NewEncoder(conn).Encode(response); err != nil {
		return fmt.Errorf("write response: %w", err)
	}
	return nil
}

// readRequest reads a single line of at most maxRequestBytes, excluding the
// newline, and decodes the whole line.
func readRequest(r io.Reader) (Request, error) {
	line, err := bufio.NewReaderSize(r, maxRequestBytes+1).ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return Request{}, fmt.Errorf("request exceeds %d bytes", maxRequestBytes)
	}
	if err != nil {
		return Request{}, fmt.Errorf("read request: %w", err)
	}

	var req Request
	if err := json.Unmarshal(line, &req); err != nil {
		return Request{}, fmt.Errorf("decode request: %w", err)
	}
	if strings.TrimSpace(req.RequestID) == "" {
		return Request{}, errors.New("request_id is required")
	}
	return req, nil
}

func failure(requestID, code string, err error) Response {
	return Response{
		Version:   ProtocolVersion,
		RequestID: requestID,
		Success:   false,
		Error:     &ProtocolError{Code: code, Message: err.Error()},
	}
}
