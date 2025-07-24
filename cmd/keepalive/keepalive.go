package keepalive

import (
    "github.com/go-logr/logr"
    "time"
)

func KeepAlive(log logr.Logger, stopChan <-chan struct{}) {
	log.Info("keepalive enabled...")
	for {
		select {
		case <-stopChan:
			log.Info("WARN: keepalive received stop signal")
			return
		case <-time.After(time.Hour):
		}
	}
}
