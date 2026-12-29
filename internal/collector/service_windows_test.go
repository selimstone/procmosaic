//go:build windows

package collector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func startPipe(t *testing.T) (path string, stop func()) {
	t.Helper()
	id, err := newRequestID()
	if err != nil {
		t.Fatal(err)
	}
	path = `\\.\pipe\procmosaic-test-` + id

	listener, err := listenPipe(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- servePipe(ctx, listener, &Server{backend: &stubBackend{}}) }()

	var stopped bool
	stop = func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("servePipe() = %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("server did not stop")
		}
	}
	t.Cleanup(stop)
	return path, stop
}

func dialTest(t *testing.T, path string) *os.File {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	conn, err := dialPipeName(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn.(*os.File)
}

func TestNamedPipeRequestResponse(t *testing.T) {
	path, _ := startPipe(t)
	client := &Client{dial: func(ctx context.Context) (io.ReadWriteCloser, error) {
		return dialPipeName(ctx, path)
	}}

	for range 3 {
		processes, err := client.ListProcesses(context.Background())
		if err != nil || len(processes) != 1 || processes[0].PID != 42 {
			t.Fatalf("ListProcesses() = %+v, %v", processes, err)
		}
	}
}

func TestNamedPipePermissions(t *testing.T) {
	path, _ := startPipe(t)
	conn := dialTest(t, path)

	sd, err := windows.GetSecurityInfo(windows.Handle(conn.Fd()),
		windows.SE_KERNEL_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	dacl := strings.ToLower(sd.String())
	if !strings.Contains(dacl, fmt.Sprintf("(a;;0x%x;;;iu)", pipeClientAccessMask)) {
		t.Errorf("interactive user rule missing: %s", dacl)
	}
	for _, denied := range []string{";;;wd)", ";;;an)"} {
		if strings.Contains(dacl, denied) {
			t.Errorf("unexpected rule %s: %s", denied, dacl)
		}
	}
}

func TestNamedPipeNameCannotBeTaken(t *testing.T) {
	path, _ := startPipe(t)
	if listener, err := listenPipe(path); err == nil {
		_ = listener.Close()
		t.Fatal("second listener must fail")
	}
}

func TestNamedPipeShutdown(t *testing.T) {
	path, stop := startPipe(t)
	conn := dialTest(t, path) // idle: sends no request
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}

	stop()

	_, err := conn.Read(make([]byte, 1))
	if err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("Read() = %v, want closed pipe", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if other, err := dialPipeName(ctx, path); err == nil {
		_ = other.Close()
		t.Fatal("dial after shutdown must fail")
	}
}
