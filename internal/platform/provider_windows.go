//go:build windows

package platform

import win "github.com/selimstone/procmosaic/internal/platform/windows"

func NewProcessProvider() ProcessProvider { return win.Provider{} }
