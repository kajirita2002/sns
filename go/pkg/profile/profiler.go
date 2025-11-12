package profile

import (
	"context"
)

type Profiler interface {
	Start(ctx context.Context) error
	Stop() error
}

const (
	ResourceTypeCPU       = "cpu"
	ResourceTypeAllocs    = "allocs"
	ResourceTypeHeap      = "heap"
	ResourceTypeBlock     = "block"
	ResourceTypeMutex     = "mutex"
	ResourceTypeGoroutine = "goroutine"
)
