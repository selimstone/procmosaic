package platform

import (
	"github.com/selimstone/procmosaic/internal/model"
)

type ProcessProvider interface {
	List() ([]model.Process, error)
	Inspect(pid int32) (model.Process, error)
}
