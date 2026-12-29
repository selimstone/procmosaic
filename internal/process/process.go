package process

import (
	"fmt"
	"runtime"
	"time"

	"github.com/selimstone/procmosaic/internal/model"
	"github.com/selimstone/procmosaic/internal/platform"
)

type Provider interface {
	List() ([]model.Process, error)
	Inspect(pid int32) (model.Process, error)
}

func NewProvider() Provider {
	return platform.NewProcessProvider()
}

func FormatTime(ms int64) string {
	if ms <= 0 {
		return ""
	}
	return time.UnixMilli(ms).UTC().Format(time.RFC3339Nano)
}

func ValidatePID(pid int) error {
	if pid <= 0 {
		return fmt.Errorf("PID must be a positive integer")
	}
	return nil
}

func OSName() string {
	if runtime.GOOS == "windows" {
		return "windows"
	}
	return runtime.GOOS
}
