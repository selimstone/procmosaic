//go:build windows

// Command procmosaic-collector runs as the Windows ProcMosaic Collector service.
package main

import (
	"context"
	"log"

	"github.com/selimstone/procmosaic/internal/collector"
	"golang.org/x/sys/windows/svc"
)

const serviceName = "ProcMosaicCollector"
const appVersion = "0.3.0-dev"

type collectorService struct{}

func (collectorService) Execute(_ []string, requests <-chan svc.ChangeRequest, statuses chan<- svc.Status) (bool, uint32) {
	statuses <- svc.Status{State: svc.StartPending, WaitHint: 10000}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- collector.ServeNamedPipe(ctx, collector.NewServer(appVersion))
	}()

	statuses <- svc.Status{
		State:   svc.Running,
		Accepts: svc.AcceptStop | svc.AcceptShutdown,
	}

	for {
		select {
		case err := <-done:
			if err != nil {
				log.Printf("Collector service stopped: %v", err)
				return false, 1
			}
			return false, 0
		case request := <-requests:
			switch request.Cmd {
			case svc.Interrogate:
				statuses <- request.CurrentStatus
			case svc.Stop, svc.Shutdown:
				statuses <- svc.Status{State: svc.StopPending, WaitHint: 10000}
				cancel()
				if err := <-done; err != nil {
					log.Printf("Collector service shutdown failed: %v", err)
					return false, 1
				}
				return false, 0
			}
		}
	}
}

func main() {
	if err := svc.Run(serviceName, collectorService{}); err != nil {
		log.Fatalf("run %s: %v", serviceName, err)
	}
}
