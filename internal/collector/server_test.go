package collector

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"testing"

	"github.com/selimstone/procmosaic/internal/model"
)

type stubBackend struct {
	err          error
	inspectedPID int32
}

func (s *stubBackend) ListProcesses() ([]model.Process, error) {
	return []model.Process{{PID: 42}}, s.err
}

func (s *stubBackend) InspectProcess(pid int32) (model.Process, error) {
	s.inspectedPID = pid
	return model.Process{PID: pid}, s.err
}

func (s *stubBackend) ListConnections() ([]model.Connection, error) {
	return []model.Connection{{PID: 7}, {PID: 42}}, s.err
}

func TestServerHandleOperations(t *testing.T) {
	tests := []struct {
		operation Operation
		pid       int32
	}{
		{OperationStatus, 0},
		{OperationListProcesses, 0},
		{OperationInspectProcess, 42},
		{OperationListConnections, 0},
	}

	for _, test := range tests {
		t.Run(string(test.operation), func(t *testing.T) {
			backend := &stubBackend{}
			server := &Server{backend: backend, appVersion: "test"}
			response := server.Handle(Request{
				Version: ProtocolVersion, RequestID: "request-1",
				Operation: test.operation, PID: test.pid,
			})
			if err := response.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if !response.Success || response.RequestID != "request-1" || !json.Valid(response.Data) {
				t.Fatalf("unexpected response: %+v", response)
			}
			if test.operation == OperationInspectProcess && backend.inspectedPID != test.pid {
				t.Fatalf("inspected PID = %d, want %d", backend.inspectedPID, test.pid)
			}
		})
	}
}

func TestServerHandleErrors(t *testing.T) {
	tests := []struct {
		name      string
		operation Operation
		pid       int32
		err       error
		code      string
	}{
		{"invalid PID", OperationInspectProcess, 0, nil, "invalid_request"},
		{"unknown operation", Operation("process.kill"), 0, nil, "invalid_request"},
		{"backend failure", OperationListProcesses, 0, errors.New("boom"), "collection_failed"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := &Server{backend: &stubBackend{err: test.err}}
			response := server.Handle(Request{
				Version: ProtocolVersion, RequestID: "request-2",
				Operation: test.operation, PID: test.pid,
			})
			if err := response.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			if response.Success || response.RequestID != "request-2" || response.Error.Code != test.code {
				t.Fatalf("unexpected response: %+v", response)
			}
		})
	}
}

func TestServeConnection(t *testing.T) {
	client, serverConn := net.Pipe()
	defer client.Close()

	server := &Server{backend: &stubBackend{}}
	done := make(chan error, 1)
	go func() { done <- server.ServeConnection(serverConn) }()

	request := Request{Version: ProtocolVersion, RequestID: "request-3", Operation: OperationStatus}
	if err := json.NewEncoder(client).Encode(request); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	var response Response
	if err := json.NewDecoder(client).Decode(&response); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if !response.Success || response.RequestID != request.RequestID {
		t.Fatalf("unexpected response: %+v", response)
	}
	if err := <-done; err != nil {
		t.Fatalf("ServeConnection() error = %v", err)
	}
}

func TestServerFiltersConnectionsByPID(t *testing.T) {
	server := &Server{backend: &stubBackend{}}
	response := server.Handle(Request{
		Version: ProtocolVersion, RequestID: "request-4",
		Operation: OperationListConnections, PID: 42,
	})
	var connections []model.Connection
	if err := json.Unmarshal(response.Data, &connections); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if len(connections) != 1 || connections[0].PID != 42 {
		t.Fatalf("connections = %+v", connections)
	}
}

func TestServeConnectionClosesOnUnreadableRequest(t *testing.T) {
	valid := `{"version":2,"request_id":"a","operation":"status"}`
	tests := map[string]string{
		"malformed":             "{\n",
		"missing request ID":    `{"version":2,"operation":"status"}` + "\n",
		"blank request ID":      `{"version":2,"request_id":"  ","operation":"status"}` + "\n",
		"second JSON same line": valid + valid + "\n",
		"oversized":             valid + strings.Repeat(" ", maxRequestBytes) + "\n",
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			client, serverConn := net.Pipe()
			defer client.Close()

			server := &Server{backend: &stubBackend{}}
			done := make(chan error, 1)
			go func() { done <- server.ServeConnection(serverConn) }()
			// The server may close before consuming everything.
			go func() { _, _ = io.WriteString(client, input) }()

			output, err := io.ReadAll(client)
			if err != nil {
				t.Fatalf("ReadAll() error = %v", err)
			}
			if len(output) != 0 {
				t.Fatalf("unexpected response: %s", output)
			}
			if err := <-done; err == nil {
				t.Fatal("ServeConnection() should return an error")
			}
		})
	}
}

type bufferConnection struct {
	io.Reader
	bytes.Buffer
	closed bool
}

func (c *bufferConnection) Read(p []byte) (int, error) { return c.Reader.Read(p) }

func (c *bufferConnection) Close() error {
	c.closed = true
	return nil
}

func TestServeConnectionWithoutDeadlineSupport(t *testing.T) {
	input := `{"version":2,"request_id":"request-5","operation":"status"}` + "\n"
	conn := &bufferConnection{Reader: strings.NewReader(input)}

	server := &Server{backend: &stubBackend{}}
	if err := server.ServeConnection(conn); err != nil {
		t.Fatalf("ServeConnection() error = %v", err)
	}
	var response Response
	if err := json.Unmarshal(conn.Bytes(), &response); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if err := response.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if !conn.closed || response.RequestID != "request-5" {
		t.Fatalf("closed = %t, response = %+v", conn.closed, response)
	}
}

func TestReadRequest(t *testing.T) {
	valid := `{"version":2,"request_id":"request-6","operation":"status"}`
	atLimit := valid + strings.Repeat(" ", maxRequestBytes-len(valid))

	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{"line at limit", atLimit + "\n", ""},
		{"line over limit", atLimit + " \n", "request exceeds"},
		{"malformed JSON", "{\"version\":\n", "decode request"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request, err := readRequest(strings.NewReader(test.input))
			if test.wantErr == "" {
				if err != nil || request.RequestID != "request-6" {
					t.Fatalf("readRequest() = %+v, %v", request, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Fatalf("readRequest() error = %v, want %q", err, test.wantErr)
			}
		})
	}
}
