package observability

import (
	"sync/atomic"
)

var criticalDegraded atomic.Bool

func SetCriticalDegraded() {
	criticalDegraded.Store(true)
}

func IsReady() bool {
	return !criticalDegraded.Load()
}

func IsLive() bool {
	return true // always alive unless process dead
}