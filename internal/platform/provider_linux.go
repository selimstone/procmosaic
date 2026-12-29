//go:build linux

package platform

import linuxprovider "github.com/selimstone/procmosaic/internal/platform/linux"

func NewProcessProvider() ProcessProvider { return linuxprovider.Provider{} }
