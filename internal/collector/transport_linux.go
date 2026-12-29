//go:build linux

package collector

import (
	"context"
	"io"
	"net"
)

const localSocketPath = "/run/procmosaic/collector.sock"

// NewLocalClient returns a client for the Collector on this machine.
func NewLocalClient() *Client {
	return &Client{dial: func(ctx context.Context) (io.ReadWriteCloser, error) {
		var dialer net.Dialer
		return dialer.DialContext(ctx, "unix", localSocketPath)
	}}
}
