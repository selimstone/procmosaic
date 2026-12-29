//go:build windows

package collector

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

const (
	maxPipeConnections = 16

	// Read and write pipe data without FILE_CREATE_PIPE_INSTANCE (0x4).
	pipeClientAccessMask = 0x0012019b
)

// pipeSecurity grants full control to SYSTEM, Administrators and the server's
// own account, and request/response access to interactive users.
func pipeSecurity() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", fmt.Errorf("get server account: %w", err)
	}
	return fmt.Sprintf("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;%s)(A;;0x%x;;;IU)",
		user.User.Sid.String(), pipeClientAccessMask), nil
}

// listenPipe fails if the name is already taken. go-winio rejects remote clients.
func listenPipe(path string) (net.Listener, error) {
	sddl, err := pipeSecurity()
	if err != nil {
		return nil, err
	}
	return winio.ListenPipe(path, &winio.PipeConfig{SecurityDescriptor: sddl})
}

// ServeNamedPipe serves the local Collector pipe until ctx ends.
func ServeNamedPipe(ctx context.Context, server *Server) error {
	listener, err := listenPipe(localPipeName)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", localPipeName, err)
	}
	return servePipe(ctx, listener, server)
}

func servePipe(ctx context.Context, listener net.Listener, server *Server) error {
	var wg sync.WaitGroup
	defer wg.Wait()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // runs before wg.Wait and closes open connections

	defer listener.Close()
	stop := context.AfterFunc(ctx, func() { _ = listener.Close() })
	defer stop()

	slots := make(chan struct{}, maxPipeConnections)
	for {
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			return nil
		}

		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("accept pipe connection: %w", err)
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			defer conn.Close()

			stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
			defer stop()

			if err := server.ServeConnection(conn); err != nil && ctx.Err() == nil {
				log.Printf("serve named pipe connection: %v", err)
			}
		}()
	}
}
