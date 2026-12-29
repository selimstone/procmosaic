package collector

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/selimstone/procmosaic/internal/model"
)

const (
	maxResponseBytes = 16 << 20
	callTimeout      = 10 * time.Second
)

// ErrUnavailable reports that no connection to the Collector could be made.
// Errors after connecting never wrap it.
var ErrUnavailable = errors.New("collector unavailable")

// Error lets callers inspect Collector failures with errors.As.
func (e *ProtocolError) Error() string {
	return fmt.Sprintf("collector error %s: %s", e.Code, e.Message)
}

// Client queries a local Collector, using one connection per call.
type Client struct {
	// dial opens a stream to the Collector. Closing the stream must unblock
	// pending reads and writes.
	dial func(context.Context) (io.ReadWriteCloser, error)
}

// Call sends one request and returns the validated response. A failure reported
// by the Collector is returned as a *ProtocolError.
func (c *Client) Call(ctx context.Context, operation Operation, pid int32) (Response, error) {
	requestID, err := newRequestID()
	if err != nil {
		return Response{}, err
	}
	request := Request{Version: ProtocolVersion, RequestID: requestID, Operation: operation, PID: pid}
	if err := request.Validate(); err != nil {
		return Response{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	conn, err := c.dial(ctx)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Response{}, ctxErr
		}
		return Response{}, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	defer conn.Close()

	// Closing the connection unblocks reads and writes when ctx ends.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	response, err := exchange(conn, request)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Response{}, ctxErr
		}
		return Response{}, err
	}
	if response.RequestID != request.RequestID {
		return Response{}, fmt.Errorf("response request_id %q does not match %q", response.RequestID, request.RequestID)
	}
	if err := response.Validate(); err != nil {
		return Response{}, fmt.Errorf("invalid response: %w", err)
	}
	if !response.Success {
		return response, response.Error
	}
	return response, nil
}

func exchange(conn io.ReadWriteCloser, request Request) (Response, error) {
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return Response{}, fmt.Errorf("send request: %w", err)
	}

	line, err := bufio.NewReader(io.LimitReader(conn, maxResponseBytes+1)).ReadBytes('\n')
	if len(line) > maxResponseBytes {
		return Response{}, fmt.Errorf("response exceeds %d bytes", maxResponseBytes)
	}
	if err != nil {
		return Response{}, fmt.Errorf("read response: %w", err)
	}

	var response Response
	if err := json.Unmarshal(line, &response); err != nil {
		return Response{}, fmt.Errorf("decode response: %w", err)
	}
	return response, nil
}

// ListProcesses returns the processes visible to the Collector.
func (c *Client) ListProcesses(ctx context.Context) ([]model.Process, error) {
	var processes []model.Process
	err := c.query(ctx, OperationListProcesses, 0, &processes)
	return processes, err
}

// InspectProcess returns the process with the given PID.
func (c *Client) InspectProcess(ctx context.Context, pid int32) (model.Process, error) {
	var process model.Process
	err := c.query(ctx, OperationInspectProcess, pid, &process)
	return process, err
}

// ListConnections returns connections, filtered by PID if pid is positive.
func (c *Client) ListConnections(ctx context.Context, pid int32) ([]model.Connection, error) {
	var connections []model.Connection
	err := c.query(ctx, OperationListConnections, pid, &connections)
	return connections, err
}

func (c *Client) query(ctx context.Context, operation Operation, pid int32, target any) error {
	response, err := c.Call(ctx, operation, pid)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(response.Data, target); err != nil {
		return fmt.Errorf("decode %s data: %w", operation, err)
	}
	return nil
}

func newRequestID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", fmt.Errorf("generate request ID: %w", err)
	}
	return hex.EncodeToString(id[:]), nil
}
