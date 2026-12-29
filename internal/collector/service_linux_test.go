//go:build linux

package collector

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// startUnix runs ServeUnix and returns a function that stops it.
func startUnix(t *testing.T, path string) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- ServeUnix(ctx, path, &Server{backend: &stubBackend{}}) }()
	t.Cleanup(cancel)

	deadline := time.Now().Add(2 * time.Second)
	for {
		info, err := os.Lstat(path)
		if err == nil && info.Mode().Perm() == socketMode {
			if conn, err := net.Dial("unix", path); err == nil {
				sendStatus(t, conn)
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("socket did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}

	return func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("ServeUnix() error = %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("ServeUnix() did not stop")
		}
	}
}

func sendStatus(t *testing.T, conn net.Conn) {
	t.Helper()
	defer conn.Close()

	request := Request{Version: ProtocolVersion, RequestID: "unix-1", Operation: OperationStatus}
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	var response Response
	if err := json.NewDecoder(conn).Decode(&response); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if !response.Success || response.RequestID != request.RequestID {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestServeUnixRemovesSocketOnCancel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.sock")
	stop := startUnix(t, path)
	stop()

	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("socket still exists: %v", err)
	}
}

func TestServeUnixReplacesStaleSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	listener.SetUnlinkOnClose(false)
	listener.Close()

	startUnix(t, path)()
}

func TestServeUnixDoesNotStealLiveSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.sock")
	stop := startUnix(t, path)
	defer stop()

	if err := ServeUnix(context.Background(), path, &Server{backend: &stubBackend{}}); err == nil {
		t.Fatal("ServeUnix() should reject a socket in use")
	}
	conn, err := net.Dial("unix", path)
	if err != nil {
		t.Fatalf("first server is unreachable: %v", err)
	}
	sendStatus(t, conn)
}

func TestServeUnixKeepsNonSocketPaths(t *testing.T) {
	tests := map[string]func(path string) error{
		"regular file": func(path string) error { return os.WriteFile(path, []byte("keep"), 0o600) },
		"symlink":      func(path string) error { return os.Symlink("missing-target", path) },
	}

	for name, create := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "c.sock")
			if err := create(path); err != nil {
				t.Fatal(err)
			}
			before, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}

			err = ServeUnix(context.Background(), path, &Server{backend: &stubBackend{}})
			if err == nil {
				t.Fatal("ServeUnix() should reject a non-socket path")
			}
			after, err := os.Lstat(path)
			if err != nil || !os.SameFile(before, after) {
				t.Fatalf("path was modified: %v", err)
			}
		})
	}
}
