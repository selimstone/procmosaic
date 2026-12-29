package collector

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
)

// pipeClient connects each call to handle over an in-memory connection.
func pipeClient(handle func(net.Conn)) *Client {
	return &Client{dial: func(context.Context) (io.ReadWriteCloser, error) {
		client, server := net.Pipe()
		go handle(server)
		return client, nil
	}}
}

func serverClient(backend Backend) *Client {
	server := &Server{backend: backend}
	return pipeClient(func(conn net.Conn) { _ = server.ServeConnection(conn) })
}

func TestClientWithServer(t *testing.T) {
	client := serverClient(&stubBackend{})
	ctx := context.Background()

	processes, err := client.ListProcesses(ctx)
	if err != nil || len(processes) != 1 || processes[0].PID != 42 {
		t.Fatalf("ListProcesses() = %+v, %v", processes, err)
	}
	process, err := client.InspectProcess(ctx, 7)
	if err != nil || process.PID != 7 {
		t.Fatalf("InspectProcess() = %+v, %v", process, err)
	}
	connections, err := client.ListConnections(ctx, 42)
	if err != nil || len(connections) != 1 || connections[0].PID != 42 {
		t.Fatalf("ListConnections() = %+v, %v", connections, err)
	}
}

func TestClientReturnsCollectorError(t *testing.T) {
	client := serverClient(&stubBackend{err: errors.New("boom")})

	_, err := client.ListProcesses(context.Background())
	var protocolErr *ProtocolError
	if !errors.As(err, &protocolErr) || protocolErr.Code != "collection_failed" {
		t.Fatalf("error = %v, want collection_failed", err)
	}
	if errors.Is(err, ErrUnavailable) {
		t.Fatal("Collector errors must not be ErrUnavailable")
	}
}

func TestClientRejectsBadResponses(t *testing.T) {
	encode := func(response Response) string {
		line, err := json.Marshal(response)
		if err != nil {
			t.Fatal(err)
		}
		return string(line) + "\n"
	}
	ok := func(id string) Response {
		return Response{Version: ProtocolVersion, RequestID: id, Success: true, Data: []byte(`[]`)}
	}

	tests := map[string]struct {
		reply func(id string) string
		want  string
	}{
		"malformed": {func(string) string { return "{\n" }, "decode response"},
		"no reply":  {func(string) string { return "" }, "read response"},
		"wrong ID":  {func(string) string { return encode(ok("other")) }, "does not match"},
		"wrong version": {func(id string) string {
			response := ok(id)
			response.Version++
			return encode(response)
		}, "protocol version"},
		"wrong data type": {func(id string) string {
			response := ok(id)
			response.Data = []byte(`{}`)
			return encode(response)
		}, "decode processes.list data"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			client := pipeClient(func(conn net.Conn) {
				defer conn.Close()
				line, err := bufio.NewReader(conn).ReadBytes('\n')
				var request Request
				if err != nil || json.Unmarshal(line, &request) != nil {
					return
				}
				_, _ = io.WriteString(conn, test.reply(request.RequestID))
			})

			_, err := client.ListProcesses(context.Background())
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
			if errors.Is(err, ErrUnavailable) {
				t.Fatal("bad responses must not be ErrUnavailable")
			}
		})
	}
}

func TestClientReportsUnavailable(t *testing.T) {
	dialErr := errors.New("no such socket")
	client := &Client{dial: func(context.Context) (io.ReadWriteCloser, error) { return nil, dialErr }}

	_, err := client.ListProcesses(context.Background())
	if !errors.Is(err, ErrUnavailable) || !errors.Is(err, dialErr) {
		t.Fatalf("error = %v, want ErrUnavailable wrapping the dial error", err)
	}
}
