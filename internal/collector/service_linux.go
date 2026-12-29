//go:build linux

package collector

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"sync"
	"syscall"
)

// socketMode grants access to the service user and its group only.
const socketMode = 0o660

// ServeUnix serves Collector requests on a Unix domain socket until ctx is
// canceled. The socket's group is the service's group, or the parent
// directory's group if that directory is setgid.
func ServeUnix(ctx context.Context, socketPath string, server *Server) error {
	if err := removeStaleSocket(socketPath); err != nil {
		return err
	}

	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socketPath, Net: "unix"})
	if err != nil {
		return fmt.Errorf("listen on %s: %w", socketPath, err)
	}
	// Remove the socket ourselves, so that a replaced path is left alone.
	listener.SetUnlinkOnClose(false)

	created, err := os.Lstat(socketPath)
	if err != nil {
		_ = listener.Close()
		return fmt.Errorf("inspect socket: %w", err)
	}
	defer func() {
		_ = listener.Close()

		current, err := os.Lstat(socketPath)
		if err == nil && os.SameFile(created, current) {
			if err := os.Remove(socketPath); err != nil {
				log.Printf("remove socket: %v", err)
			}
		}
	}()

	if err := os.Chmod(socketPath, socketMode); err != nil {
		return fmt.Errorf("set socket permissions: %w", err)
	}

	stop := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stop()

	// Let in-flight requests finish before returning.
	var connections sync.WaitGroup
	defer connections.Wait()

	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept connection: %w", err)
		}
		connections.Add(1)
		go func() {
			defer connections.Done()
			if err := server.ServeConnection(conn); err != nil {
				log.Printf("serve connection: %v", err)
			}
		}()
	}
}

// removeStaleSocket removes a socket that no process is listening on. It never
// removes any other kind of file, including symlinks.
func removeStaleSocket(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect socket path: %w", err)
	}
	if info.Mode().Type() != fs.ModeSocket {
		return fmt.Errorf("%s exists and is not a socket", path)
	}

	conn, err := net.Dial("unix", path)
	if err == nil {
		_ = conn.Close()
		return fmt.Errorf("%s is already in use", path)
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return fmt.Errorf("check existing socket: %w", err)
	}
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove stale socket: %w", err)
	}
	return nil
}
