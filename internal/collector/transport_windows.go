//go:build windows

package collector

import (
	"context"
	"errors"
	"io"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const localPipeName = `\\.\pipe\procmosaic-collector`

const (
	// Limit the server to identifying, not impersonating, this client.
	securitySQOSPresent    = 0x00100000
	securityIdentification = 0x00010000

	// WaitNamedPipeW cannot be cancelled, so wait in short slices.
	pipeWaitSlice = 100 * time.Millisecond
)

var procWaitNamedPipe = windows.NewLazySystemDLL("kernel32.dll").NewProc("WaitNamedPipeW")

// NewLocalClient returns a client for the Collector on this machine.
func NewLocalClient() *Client {
	return &Client{dial: dialPipe}
}

func dialPipe(ctx context.Context) (io.ReadWriteCloser, error) {
	return dialPipeName(ctx, localPipeName)
}

func dialPipeName(ctx context.Context, pipeName string) (io.ReadWriteCloser, error) {
	name, err := windows.UTF16PtrFromString(pipeName)
	if err != nil {
		return nil, err
	}

	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		handle, err := windows.CreateFile(
			name,
			pipeClientAccessMask,
			0,
			nil,
			windows.OPEN_EXISTING,
			windows.FILE_FLAG_OVERLAPPED|securitySQOSPresent|securityIdentification,
			0,
		)
		if err == nil {
			return os.NewFile(uintptr(handle), pipeName), nil
		}
		if !errors.Is(err, windows.ERROR_PIPE_BUSY) {
			return nil, err
		}

		ok, _, err := procWaitNamedPipe.Call(
			uintptr(unsafe.Pointer(name)),
			uintptr(pipeWaitSlice.Milliseconds()),
		)
		if ok == 0 && !errors.Is(err, windows.ERROR_SEM_TIMEOUT) {
			return nil, err
		}
	}
}
