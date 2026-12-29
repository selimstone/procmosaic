//go:build linux

// Command procmosaic-collector serves read-only process and connection data on
// a local Unix socket.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/selimstone/procmosaic/internal/collector"
)

const socketPath = "/run/procmosaic/collector.sock"
const appVersion = "0.3.0-dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "procmosaic-collector: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return collector.ServeUnix(ctx, socketPath, collector.NewServer(appVersion))
}
